package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"regexp"

	"golang.org/x/term"

	"github.com/andxyz/api-cli/internal/request"
)

var jsonToken = regexp.MustCompile(`"(?:[^"\\]|\\.)*"|[{}\[\],:]`)

// printJSON prints the value with the layout and the colors of hurl.
func (a *app) printJSON(out io.Writer, value any) error {
	var text bytes.Buffer
	encoder := json.NewEncoder(&text)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(value); err != nil {
		return err
	}
	if !useColor(request.Color(a.color), out) {
		_, err := out.Write(text.Bytes())
		return err
	}
	var colored bytes.Buffer
	last := 0
	for _, at := range jsonToken.FindAllIndex(text.Bytes(), -1) {
		color := "\x1b[1;39m" // punctuation
		if text.Bytes()[at[0]] == '"' {
			color = "\x1b[0;32m"
			if text.Bytes()[at[1]] == ':' {
				color = "\x1b[1;34m"
			}
		}
		colored.Write(text.Bytes()[last:at[0]])
		colored.WriteString(color)
		colored.Write(text.Bytes()[at[0]:at[1]])
		colored.WriteString("\x1b[0m")
		last = at[1]
	}
	colored.Write(text.Bytes()[last:])
	_, err := out.Write(colored.Bytes())
	return err
}

func useColor(color request.Color, out io.Writer) bool {
	if color != request.ColorAuto {
		return color == request.ColorAlways
	}
	file, ok := out.(*os.File)
	return ok && os.Getenv("NO_COLOR") == "" && term.IsTerminal(int(file.Fd()))
}
