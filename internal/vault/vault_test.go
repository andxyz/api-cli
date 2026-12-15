package vault

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type fakeCache struct {
	entries map[string]string
	err     error
}

func (c *fakeCache) get(account string) (string, error) {
	if c.err != nil {
		return "", c.err
	}
	key, ok := c.entries[account]
	if !ok {
		return "", errNotCached
	}
	return key, nil
}

func (c *fakeCache) set(account, key string) error {
	if c.err == nil {
		c.entries[account] = key
	}
	return c.err
}

func (c *fakeCache) delete(account string) error {
	delete(c.entries, account)
	return c.err
}

// user answers the prompts of a vault and counts them.
type user struct {
	password string
	prompts  int
}

func (u *user) ask(string) (string, error) {
	u.prompts++
	return u.password, nil
}

func testVault(t *testing.T) (*Vault, *user, *fakeCache, *bytes.Buffer) {
	t.Helper()
	t.Setenv(PasswordEnv, "")
	u, c, warnings := &user{password: "correct horse"}, &fakeCache{entries: map[string]string{}}, &bytes.Buffer{}
	v := &Vault{dir: filepath.Join(t.TempDir(), AppID), cache: c, askPassword: u.ask, warn: warnings, workFactor: 10}
	if err := v.Init(); err != nil {
		t.Fatal(err)
	}
	u.prompts = 0
	return v, u, c, warnings
}

// nextRun returns the vault as a new process would see it.
func nextRun(v *Vault) *Vault {
	next := *v
	next.identity = nil
	return &next
}

func mustGet(t *testing.T, v *Vault, name, want string) {
	t.Helper()
	if got, err := v.Get(name); err != nil || got != want {
		t.Fatalf("Get(%q) = %q, %v, want %q", name, got, err, want)
	}
}

func mustSet(t *testing.T, v *Vault, name, value string) {
	t.Helper()
	if err := v.Set(name, value); err != nil {
		t.Fatal(err)
	}
}

func TestOnePasswordUnlocksEverySecret(t *testing.T) {
	v, u, _, _ := testVault(t)
	mustSet(t, v, "linear/api-key", "first")
	mustSet(t, v, "linear/api-key", "second")
	mustSet(t, v, "other", "value = with # signs")
	if u.prompts != 0 {
		t.Errorf("Set asked for the password %d times, want 0", u.prompts)
	}

	mustGet(t, v, "linear/api-key", "second")
	mustGet(t, v, "other", "value = with # signs")
	if u.prompts != 1 {
		t.Errorf("one run asked %d times, want 1", u.prompts)
	}
	mustGet(t, nextRun(v), "other", "value = with # signs")
	if u.prompts != 1 {
		t.Errorf("a cached run asked again, %d prompts in total", u.prompts)
	}

	if err := v.Lock(); err != nil {
		t.Fatal(err)
	}
	mustGet(t, nextRun(v), "other", "value = with # signs")
	if u.prompts != 2 {
		t.Errorf("after Lock there were %d prompts in total, want 2", u.prompts)
	}
}

func TestWrongPassword(t *testing.T) {
	v, u, c, _ := testVault(t)
	mustSet(t, v, "a", "value")
	u.password = "wrong"
	if _, err := v.Get("a"); err == nil || err.Error() != "wrong password" {
		t.Errorf("got %v, want wrong password", err)
	}
	if len(c.entries) != 0 {
		t.Error("a failed unlock must not fill the cache")
	}
}

func TestPasswordVariableSkipsPromptAndCache(t *testing.T) {
	v, u, c, _ := testVault(t)
	mustSet(t, v, "a", "value")
	t.Setenv(PasswordEnv, u.password)
	mustGet(t, v, "a", "value")
	if u.prompts != 0 || len(c.entries) != 0 {
		t.Errorf("prompts = %d, cache entries = %d, want 0 and 0", u.prompts, len(c.entries))
	}
}

func TestBrokenCacheWarnsAndAsks(t *testing.T) {
	v, u, c, warnings := testVault(t)
	mustSet(t, v, "a", "value")
	c.err = errors.New("cache is broken")
	mustGet(t, v, "a", "value")
	if u.prompts != 1 || strings.Count(warnings.String(), "cache is broken") != 2 {
		t.Errorf("prompts = %d, warnings = %q", u.prompts, warnings)
	}
}

func TestMissingSecretDoesNotAsk(t *testing.T) {
	v, u, _, _ := testVault(t)
	if _, err := v.Get("nope"); err == nil || !strings.Contains(err.Error(), "aapi secrets set nope") {
		t.Errorf("got %v", err)
	}
	if u.prompts != 0 {
		t.Error("a missing secret must not cost a password prompt")
	}
}

func TestInitRefusesToOverwrite(t *testing.T) {
	v, _, _, _ := testVault(t)
	mustSet(t, v, "a", "value")
	if err := v.Init(); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Errorf("got %v", err)
	}
	mustGet(t, v, "a", "value")
}

func TestInitChecksPassword(t *testing.T) {
	for name, answers := range map[string][]string{"mismatch": {"one", "two"}, "empty": {"", ""}} {
		t.Run(name, func(t *testing.T) {
			t.Setenv(PasswordEnv, "")
			v := &Vault{dir: t.TempDir(), askPassword: func(string) (string, error) {
				answer := answers[0]
				answers = answers[1:]
				return answer, nil
			}}
			if err := v.Init(); err == nil {
				t.Error("Init must fail")
			}
			if files, _ := os.ReadDir(v.dir); len(files) != 0 {
				t.Errorf("Init left files: %v", files)
			}
		})
	}
}

func TestNoStore(t *testing.T) {
	v := &Vault{dir: filepath.Join(t.TempDir(), "none")}
	_, getErr := v.Get("a")
	for _, err := range []error{getErr, v.Set("a", "b"), v.Lock()} {
		if err == nil || !strings.Contains(err.Error(), "aapi secrets init") {
			t.Errorf("got %v", err)
		}
	}
	if names, err := v.List(); len(names) != 0 || err != nil {
		t.Errorf("List() = %v, %v", names, err)
	}
}

func TestRejectsBadInput(t *testing.T) {
	v, _, _, _ := testVault(t)
	for _, name := range []string{"", "/", "a/", "/a", "a//b", "..", "../a", "a/../b", "A", "a_b", "a b", "a.age", "a\n"} {
		if err := v.Set(name, "value"); err == nil {
			t.Errorf("Set accepted the name %q", name)
		}
	}
	for _, value := range []string{"", "a\nb", "a\r"} {
		if err := v.Set("a", value); err == nil {
			t.Errorf("Set accepted the value %q", value)
		}
	}
}

func TestFilesArePrivateAndEncrypted(t *testing.T) {
	v, _, _, _ := testVault(t)
	mustSet(t, v, "linear/api-key", "PLAINTEXT")
	mustSet(t, v, "other", "PLAINTEXT")
	if names, err := v.List(); err != nil || !slices.Equal(names, []string{"linear/api-key", "other"}) {
		t.Errorf("List() = %v, %v", names, err)
	}
	files := 0
	err := filepath.WalkDir(v.dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		want := fs.FileMode(0o600)
		if entry.IsDir() {
			want = 0o700
		} else {
			files++
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			if bytes.Contains(data, []byte("PLAINTEXT")) || bytes.Contains(data, []byte("SECRET-KEY")) {
				t.Errorf("%s has plain text", path)
			}
		}
		if info.Mode().Perm() != want {
			t.Errorf("%s has mode %o, want %o", path, info.Mode().Perm(), want)
		}
		return nil
	})
	if err != nil || files != 4 {
		t.Errorf("found %d files, want 4, and no temporary files; error %v", files, err)
	}
}

func TestNewUsesXDGDataHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	for value, want := range map[string]string{
		"/data":    "/data/andxyz-com-api-cli",
		"":         home + "/.local/share/andxyz-com-api-cli",
		"relative": home + "/.local/share/andxyz-com-api-cli",
	} {
		t.Setenv("XDG_DATA_HOME", value)
		if v, err := New(); err != nil || v.Dir() != want {
			t.Errorf("XDG_DATA_HOME=%q gives %q, %v, want %q", value, v.Dir(), err, want)
		}
	}
}
