package vault

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

const (
	securityTool = "/usr/bin/security"
	exitNotFound = 44 // errSecItemNotFound
)

// systemCache keeps the key in the login Keychain.
type systemCache struct{}

func (systemCache) get(account string) (string, error) {
	out, err := security("", "find-generic-password", "-s", AppID, "-a", account, "-w")
	return strings.TrimSpace(out), err
}

// set sends the command on stdin, because other users can read command lines.
// The key needs no quotes: it has only capital letters, digits and dashes.
func (c systemCache) set(account, key string) error {
	command := fmt.Sprintf("add-generic-password -U -s %s -a %s -w %s\n", AppID, account, key)
	if _, err := security(command, "-i"); err != nil {
		return err
	}
	// `security -i` can exit with 0 after a command fails, so read the entry back.
	if stored, err := c.get(account); err != nil {
		return err
	} else if stored != key {
		return errors.New("the Keychain did not store the key")
	}
	return nil
}

func (systemCache) delete(account string) error {
	_, err := security("", "delete-generic-password", "-s", AppID, "-a", account)
	if errors.Is(err, errNotCached) {
		return nil
	}
	return err
}

func security(stdin string, args ...string) (string, error) {
	var stdout, stderr bytes.Buffer
	cmd := exec.Command(securityTool, args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = strings.NewReader(stdin), &stdout, &stderr
	err := cmd.Run()
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == exitNotFound {
		return "", errNotCached
	} else if err != nil {
		return "", fmt.Errorf("Keychain: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return stdout.String(), nil
}
