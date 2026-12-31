package cli

import (
	"bytes"
	"os/exec"
	"regexp"
	"strings"
	"testing"
)

func TestPrintJSON(t *testing.T) {
	value := []map[string]any{{"title": `a "quoted": <title> \`, "list": []string{}}}
	const plain = "[\n  {\n    \"list\": [],\n    \"title\": \"a \\\"quoted\\\": <title> \\\\\"\n  }\n]\n"
	for _, color := range []string{"auto", "never", "always"} {
		var out bytes.Buffer
		if err := (&app{color: color}).printJSON(&out, value); err != nil {
			t.Fatal(err)
		}
		if got := strings.Contains(out.String(), "\x1b["); got != (color == "always") {
			t.Errorf("--color %s: color = %v", color, got)
		}
		if got := regexp.MustCompile(`\x1b\[[0-9;]*m`).ReplaceAllString(out.String(), ""); got != plain {
			t.Errorf("--color %s: got %s, want %s", color, got, plain)
		}
		if color == "always" {
			for _, want := range []string{"\x1b[1;34m\"title\"\x1b[0m\x1b[1;39m:\x1b[0m", "\x1b[0;32m\"a \\\"quoted\\\": <title> \\\\\"\x1b[0m"} {
				if !strings.Contains(out.String(), want) {
					t.Errorf("no %q in %q", want, out.String())
				}
			}
		}
	}
}

func TestQuote(t *testing.T) {
	for text, want := range map[string]string{
		"andxyz/lb-4-api":   "andxyz/lb-4-api",
		"my project":        "'my project'",
		"it's $(rm) `x`":    `'it'\''s $(rm) ` + "`x`'",
		"a\\'; rm\n\x1b[0m": `'a'\''; rm[0m'`,
		"":                  "''",
	} {
		if got := quote(text); got != want {
			t.Errorf("%q: got %s, want %s", text, got, want)
		}
	}
}

func TestQuoteInShells(t *testing.T) {
	const text = "LB-7: it's $(id) `id` \"x\" $HOME ; | & > * ~ !"
	for _, shell := range [][]string{{"sh", "-c"}, {"zsh", "-f", "-c"}, {"fish", "--no-config", "-c"}} {
		if _, err := exec.LookPath(shell[0]); err != nil {
			t.Logf("%s is not on the PATH", shell[0])
			continue
		}
		out, err := exec.Command(shell[0], append(shell[1:], "printf %s "+quote(text))...).Output()
		if err != nil || string(out) != text {
			t.Errorf("%s gives %q, %v", shell[0], out, err)
		}
	}
}
