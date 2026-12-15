// Package vault keeps secrets in age files that one password unlocks.
//
// The store holds a private key encrypted with the password (identity.age),
// the matching public key (recipient.txt) and one encrypted file per secret.
// Adding a secret needs only the public key, so it never asks for the password.
package vault

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"filippo.io/age"
)

// AppID names everything that is stored on the system.
const AppID = "andxyz-com-api-cli"

const (
	identityFile  = "identity.age"
	recipientFile = "recipient.txt"
	secretsDir    = "secrets"
	secretExt     = ".age"
)

// No underscore is allowed, because callers use it to build unique placeholders.
var validName = regexp.MustCompile(`^[a-z0-9-]+(/[a-z0-9-]+)*$`)

// Vault reads and writes one store. Create it with New.
type Vault struct {
	dir         string
	cache       cache
	askPassword func(prompt string) (string, error)
	warn        io.Writer
	workFactor  int                 // scrypt work factor, 0 for the default of age
	identity    *age.HybridIdentity // set after the first unlock
}

// New returns the vault of the current user. It does not touch the disk.
func New() (*Vault, error) {
	data := os.Getenv("XDG_DATA_HOME")
	if !filepath.IsAbs(data) { // the XDG specification says to ignore relative paths
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		data = filepath.Join(home, ".local", "share")
	}
	return &Vault{
		dir:         filepath.Join(data, AppID),
		cache:       systemCache{},
		askPassword: readHidden,
		warn:        os.Stderr,
	}, nil
}

// Dir returns the directory of the store.
func (v *Vault) Dir() string { return v.dir }

// Init creates the store. It never replaces an existing one.
func (v *Vault) Init() error {
	path := filepath.Join(v.dir, identityFile)
	if _, err := os.Lstat(path); err == nil {
		return fmt.Errorf("%s already exists", path)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}

	password, err := v.newPassword()
	if err != nil {
		return err
	}
	lock, err := age.NewScryptRecipient(password)
	if err != nil {
		return err
	}
	if v.workFactor != 0 {
		lock.SetWorkFactor(v.workFactor)
	}
	identity, err := age.GenerateHybridIdentity()
	if err != nil {
		return err
	}
	encrypted, err := encrypt(identity.String()+"\n", lock)
	if err != nil {
		return err
	}
	// The identity comes last, because it marks the store as complete.
	if err := writeFile(filepath.Join(v.dir, recipientFile), []byte(identity.Recipient().String()+"\n")); err != nil {
		return err
	}
	return writeFile(path, encrypted)
}

// Set stores or replaces one secret.
func (v *Vault) Set(name, value string) error {
	path, err := v.secretPath(name)
	if err != nil {
		return err
	}
	if value == "" || strings.ContainsAny(value, "\r\n") {
		return errors.New("the value must be one line that is not empty")
	}
	recipient, err := v.recipient()
	if err != nil {
		return err
	}
	encrypted, err := encrypt(value, recipient)
	if err != nil {
		return err
	}
	return writeFile(path, encrypted)
}

// Get decrypts one secret. It unlocks the store first if needed.
func (v *Vault) Get(name string) (string, error) {
	path, err := v.secretPath(name)
	if err != nil {
		return "", err
	}
	if _, err := v.recipient(); err != nil {
		return "", err
	}
	// Read before the unlock, so that a wrong name does not cost a password prompt.
	encrypted, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return "", fmt.Errorf("no secret named %q. Add it with: aapi secrets set %s", name, name)
	} else if err != nil {
		return "", err
	}
	identity, err := v.unlock()
	if err != nil {
		return "", err
	}
	value, err := decrypt(encrypted, identity)
	if err != nil {
		return "", fmt.Errorf("cannot decrypt %s: %w", path, err)
	}
	return value, nil
}

// List returns the names of all secrets. It never unlocks the store.
func (v *Vault) List() ([]string, error) {
	root := filepath.Join(v.dir, secretsDir)
	var names []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		name, isSecret := strings.CutSuffix(filepath.ToSlash(rel), secretExt)
		if !entry.IsDir() && isSecret && validName.MatchString(name) {
			names = append(names, name)
		}
		return nil
	})
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	return names, err
}

func (v *Vault) secretPath(name string) (string, error) {
	if !validName.MatchString(name) {
		return "", fmt.Errorf("invalid secret name %q: use lowercase letters, digits and dashes, with / between groups, for example linear/api-key", name)
	}
	return filepath.Join(v.dir, secretsDir, filepath.FromSlash(name)+secretExt), nil
}

func (v *Vault) recipient() (*age.HybridRecipient, error) {
	path := filepath.Join(v.dir, recipientFile)
	text, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("no secret store in %s. Create it with: aapi secrets init", v.dir)
	} else if err != nil {
		return nil, err
	}
	recipient, err := age.ParseHybridRecipient(strings.TrimSpace(string(text)))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return recipient, nil
}

func encrypt(text string, recipient age.Recipient) ([]byte, error) {
	var out bytes.Buffer
	w, err := age.Encrypt(&out, recipient)
	if err != nil {
		return nil, err
	}
	if _, err := io.WriteString(w, text); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func decrypt(data []byte, identity age.Identity) (string, error) {
	r, err := age.Decrypt(bytes.NewReader(data), identity)
	if err != nil {
		return "", err
	}
	text, err := io.ReadAll(r)
	return string(text), err
}

// writeFile replaces path in one step, readable only by the owner.
func writeFile(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".tmp-*") // CreateTemp uses mode 0600
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // fails after the rename, which is fine
	_, err = tmp.Write(data)
	if err == nil {
		err = tmp.Sync()
	}
	if err := errors.Join(err, tmp.Close()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
