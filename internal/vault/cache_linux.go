package vault

import (
	"errors"
	"fmt"
	"runtime"

	"golang.org/x/sys/unix"
)

const (
	keyType = "user"
	// Full access for a process that possesses the key, and view, read and
	// search for every other process of the same user. See keyrings(7).
	keyPermissions = 0x3f0b0000
	maxKeySize     = 4096
)

// systemCache keeps the key in the user keyring of the kernel. The kernel
// drops it at a reboot, or when the last process of the user ends.
type systemCache struct{}

func (systemCache) get(account string) (string, error) {
	id, err := findKey(account)
	if err != nil {
		return "", err
	}
	buf := make([]byte, maxKeySize)
	n, err := unix.KeyctlBuffer(unix.KEYCTL_READ, id, buf, 0)
	if err != nil {
		return "", fmt.Errorf("kernel keyring: %w", err)
	}
	if n > len(buf) {
		return "", errors.New("kernel keyring: the entry is too large")
	}
	return string(buf[:n]), nil
}

// set creates the key in the process keyring first. Only a process that
// possesses a key can change its permissions, and a key that goes straight into
// the user keyring is not possessed in every kind of login session.
func (systemCache) set(account, key string) error {
	runtime.LockOSThread() // the process keyring belongs to the thread that creates it
	defer runtime.UnlockOSThread()

	id, err := unix.AddKey(keyType, description(account), []byte(key), unix.KEY_SPEC_PROCESS_KEYRING)
	if err != nil {
		return fmt.Errorf("kernel keyring: %w", err)
	}
	if err := unix.KeyctlSetperm(id, keyPermissions); err != nil {
		return fmt.Errorf("kernel keyring: %w", err)
	}
	if _, err := unix.KeyctlInt(unix.KEYCTL_LINK, id, unix.KEY_SPEC_USER_KEYRING, 0, 0); err != nil {
		return fmt.Errorf("kernel keyring: %w", err)
	}
	return nil
}

func (systemCache) delete(account string) error {
	id, err := findKey(account)
	if errors.Is(err, errNotCached) {
		return nil
	} else if err != nil {
		return err
	}
	if _, err := unix.KeyctlInt(unix.KEYCTL_UNLINK, id, unix.KEY_SPEC_USER_KEYRING, 0, 0); err != nil {
		return fmt.Errorf("kernel keyring: %w", err)
	}
	return nil
}

func findKey(account string) (int, error) {
	id, err := unix.KeyctlSearch(unix.KEY_SPEC_USER_KEYRING, keyType, description(account), 0)
	if errors.Is(err, unix.ENOKEY) || errors.Is(err, unix.EKEYEXPIRED) || errors.Is(err, unix.EKEYREVOKED) {
		return 0, errNotCached
	} else if err != nil {
		return 0, fmt.Errorf("kernel keyring: %w", err)
	}
	return id, nil
}

func description(account string) string { return AppID + ":" + account }
