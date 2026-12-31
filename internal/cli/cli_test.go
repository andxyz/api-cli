package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/andxyz/api-cli/internal/vault"
)

// run starts a new command line each time, like a new process.
func run(t *testing.T, stdin string, args ...string) (stdout string, err error) {
	t.Helper()
	stdout, _, err = runBoth(t, stdin, args...)
	return stdout, err
}

func runBoth(t *testing.T, stdin string, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	v, err := vault.New()
	if err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	root := newRoot(v)
	root.SetArgs(args)
	root.SetIn(strings.NewReader(stdin))
	root.SetOut(&out)
	root.SetErr(&errOut)
	err = root.Execute()
	return out.String(), errOut.String(), err
}

// newStore creates a store in a temporary directory. The password variable keeps
// these tests away from the terminal and from the real cache of the user.
func newStore(t *testing.T) {
	t.Helper()
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv(vault.PasswordEnv, "test password")
	if _, err := run(t, "", "secrets", "init"); err != nil {
		t.Fatal(err)
	}
	if _, err := run(t, "first value\n", "secrets", "set", "linear/api-key", "-"); err != nil {
		t.Fatal(err)
	}
}

func TestSecrets(t *testing.T) {
	newStore(t)
	if out, err := run(t, "", "secrets", "get", "linear/api-key"); err != nil || out != "first value\n" {
		t.Errorf("get = %q, %v", out, err)
	}
	if out, err := run(t, "", "secrets", "list"); err != nil || out != "linear/api-key\n" {
		t.Errorf("list = %q, %v", out, err)
	}
	if _, err := run(t, "", "secrets", "set", "linear/api-key", "lin_api_x"); err == nil || !strings.Contains(err.Error(), "stdin") {
		t.Errorf("a value as an argument must fail, got %v", err)
	}
}

func TestCompletion(t *testing.T) {
	newStore(t)
	t.Setenv(vault.PasswordEnv, "wrong password") // completion must not unlock the store
	for _, test := range []struct{ args, want string }{
		{"", "linear_todos\tList the Todo issues of a Linear project\n"},
		{"", "secrets\tManage the encrypted secrets\n"},
		{"linear_todos|", ":4\n"}, // no file names
		{"linear_active|", ":4\n"},
		{"linear_done|", ":4\n"},
		{"linear_current|", ":4\n"},
		{"linear_next|", ":4\n"},
		{"linear_start|", ":4\n"},
		{"linear_followup|", ":4\n"},
		{"secrets|", "lock\t"},
		{"secrets|get|", "linear/api-key\n:4\n"},
		{"secrets|set|lin", "linear/api-key\n:4\n"},
		{"linear_todos|--color|", "auto\tonly in a terminal\nalways\nnever\n:4\n"},
	} {
		args := append([]string{"__complete"}, strings.Split(test.args, "|")...)
		if out, err := run(t, "", args...); err != nil || !strings.Contains(out, test.want) {
			t.Errorf("%q gives %q, %v, want %q", test.args, out, err, test.want)
		}
	}
}

func TestInvalidColor(t *testing.T) {
	if _, err := run(t, "", "linear_todos", "--color", "pink"); err == nil || !strings.Contains(err.Error(), "--color") {
		t.Errorf("got %v", err)
	}
}
