package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"regexp"
	"strings"

	"golang.org/x/term"

	"github.com/andxyz/api-cli/internal/request"
)

var jsonToken = regexp.MustCompile(`"(?:[^"\\]|\\.)*":?|[{}\[\],]`)

// printJSON prints the value with the layout and the colors of hurl.
func (a *app) printJSON(out io.Writer, value any) error {
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(value); err != nil {
		return err
	}
	text := buffer.String()
	color := request.Color(a.color) == request.ColorAlways
	if file, ok := out.(*os.File); ok && request.Color(a.color) == request.ColorAuto {
		color = os.Getenv("NO_COLOR") == "" && term.IsTerminal(int(file.Fd()))
	}
	if color {
		text = jsonToken.ReplaceAllStringFunc(text, func(token string) string {
			if key, ok := strings.CutSuffix(token, ":"); ok {
				return "\x1b[1;34m" + key + "\x1b[0m\x1b[1;39m:\x1b[0m"
			}
			if token[0] == '"' {
				return "\x1b[0;32m" + token + "\x1b[0m"
			}
			return "\x1b[1;39m" + token + "\x1b[0m"
		})
	}
	_, err := io.WriteString(out, text)
	return err
}
