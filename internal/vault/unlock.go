package vault

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"filippo.io/age"
	"golang.org/x/term"
)

// PasswordEnv names the variable that replaces the password prompt and the cache.
const PasswordEnv = "ANDXYZ_COM_API_CLI_PASSWORD"

// cache keeps the unlocked private key between runs. Each supported system has
// its own systemCache, in cache_darwin.go and cache_linux.go.
type cache interface {
	get(account string) (string, error) // errNotCached if there is no entry
	set(account, key string) error
	delete(account string) error // no error if there is no entry
}

var errNotCached = errors.New("not cached")

// ErrNoTerminal means that a prompt was needed but nobody can answer it.
var ErrNoTerminal = errors.New("there is no terminal to ask for input")

// Lock removes the unlocked private key from the cache.
func (v *Vault) Lock() error {
	recipient, err := v.recipient()
	if err != nil {
		return err
	}
	v.identity = nil
	return v.cache.delete(account(recipient))
}

// unlock returns the private key from memory, the cache or the password.
func (v *Vault) unlock() (*age.HybridIdentity, error) {
	if v.identity != nil {
		return v.identity, nil
	}
	recipient, err := v.recipient()
	if err != nil {
		return nil, err
	}

	useCache := os.Getenv(PasswordEnv) == ""
	if useCache {
		key, err := v.cache.get(account(recipient))
		if err == nil {
			if v.identity, err = age.ParseHybridIdentity(key); err == nil {
				return v.identity, nil
			}
		}
		if !errors.Is(err, errNotCached) {
			fmt.Fprintf(v.warn, "warning: cannot read the cached key: %v\n", err)
		}
	}

	identity, err := v.unlockWithPassword()
	if err != nil {
		return nil, err
	}
	if identity.Recipient().String() != recipient.String() {
		return nil, fmt.Errorf("%s and %s in %s do not belong together", identityFile, recipientFile, v.dir)
	}
	if useCache {
		if err := v.cache.set(account(recipient), identity.String()); err != nil {
			fmt.Fprintf(v.warn, "warning: cannot cache the key, so the next run asks for the password again: %v\n", err)
		}
	}
	v.identity = identity
	return identity, nil
}

func (v *Vault) unlockWithPassword() (*age.HybridIdentity, error) {
	path := filepath.Join(v.dir, identityFile)
	encrypted, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	password := os.Getenv(PasswordEnv)
	if password == "" {
		if password, err = v.askPassword("Password for " + v.dir + ": "); err != nil {
			return nil, hintPasswordEnv(err)
		}
	}
	if password == "" {
		return nil, errors.New("the password must not be empty")
	}
	lock, err := age.NewScryptIdentity(password)
	if err != nil {
		return nil, err
	}
	key, err := decrypt(encrypted, lock)
	var noMatch *age.NoIdentityMatchError
	if errors.As(err, &noMatch) {
		return nil, errors.New("wrong password")
	} else if err != nil {
		return nil, fmt.Errorf("cannot decrypt %s: %w", path, err)
	}
	return age.ParseHybridIdentity(strings.TrimSpace(key))
}

// newPassword asks for a password two times.
func (v *Vault) newPassword() (string, error) {
	if password := os.Getenv(PasswordEnv); password != "" {
		return password, nil
	}
	password, err := v.askPassword("New password for " + v.dir + ": ")
	if err != nil {
		return "", hintPasswordEnv(err)
	}
	if password == "" {
		return "", errors.New("the password must not be empty")
	}
	repeated, err := v.askPassword("Repeat the password: ")
	if err != nil {
		return "", err
	}
	if password != repeated {
		return "", errors.New("the passwords do not match")
	}
	return password, nil
}

func hintPasswordEnv(err error) error {
	if errors.Is(err, ErrNoTerminal) {
		return fmt.Errorf("%w. Set %s to skip the prompt", err, PasswordEnv)
	}
	return err
}

// AskValue reads one hidden line from the terminal.
func (v *Vault) AskValue(prompt string) (string, error) { return v.askPassword(prompt) }

// account names the cache entry after the public key, so that a new store
// never matches the entry of an old one.
func account(recipient *age.HybridRecipient) string {
	sum := sha256.Sum256([]byte(recipient.String()))
	return hex.EncodeToString(sum[:8])
}

// readHidden uses the terminal itself, so that stdin and stdout stay free for data.
func readHidden(prompt string) (string, error) {
	tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
	if err != nil {
		return "", ErrNoTerminal
	}
	defer tty.Close()
	fd := int(tty.Fd())
	state, err := term.GetState(fd)
	if err != nil {
		return "", err
	}

	// Without this, Ctrl-C at the prompt leaves the terminal with hidden input.
	interrupted := make(chan os.Signal, 1)
	signal.Notify(interrupted, os.Interrupt, syscall.SIGTERM)
	done := make(chan struct{})
	defer func() { signal.Stop(interrupted); close(done) }()
	go func() {
		select {
		case <-interrupted:
			term.Restore(fd, state)
			fmt.Fprintln(tty)
			os.Exit(130)
		case <-done:
		}
	}()

	fmt.Fprint(tty, prompt)
	input, err := term.ReadPassword(fd)
	fmt.Fprintln(tty)
	return string(input), err
}
