package vault

import (
	"errors"
	"testing"

	"golang.org/x/sys/unix"
)

func TestKernelKeyring(t *testing.T) {
	const account = "test-account"
	var c systemCache
	_, err := c.get(account)
	if errors.Is(err, unix.EPERM) || errors.Is(err, unix.ENOSYS) {
		t.Skipf("this system blocks the kernel keyring: %v", err)
	}
	if !errors.Is(err, errNotCached) {
		t.Fatalf("get before set: %v", err)
	}
	t.Cleanup(func() { c.delete(account) })

	for _, key := range []string{"AGE-FIRST", "AGE-SECOND"} {
		if err := c.set(account, key); err != nil {
			t.Fatal(err)
		}
		if got, err := c.get(account); err != nil || got != key {
			t.Fatalf("get = %q, %v, want %q", got, err, key)
		}
	}
	for range 2 {
		if err := c.delete(account); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := c.get(account); !errors.Is(err, errNotCached) {
		t.Errorf("get after delete: %v", err)
	}
}
