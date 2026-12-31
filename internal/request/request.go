// Package request renders an embedded hurl template and runs it with hurl.
//
// A template has two kinds of placeholder. Go replaces <% %> before hurl
// starts: use it for secrets and for structure. Hurl replaces {{ }}: use it for
// values, because hurl escapes them where needed.
package request

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"slices"
	"strings"
	"text/template"
)

//go:embed templates/*.hurl
var embedded embed.FS

// Color says when hurl colors its output.
type Color string

const (
	ColorAuto   Color = "auto" // only in a terminal, and not if NO_COLOR is set
	ColorAlways Color = "always"
	ColorNever  Color = "never"
)

// Request is one run of a template.
type Request struct {
	Template string            // file name without .hurl
	Data     any               // for <% if %> and similar, can be nil
	Vars     map[string]string // values for {{ }}
	Color    Color
}

// Runner runs requests. All fields except HideEnv are required.
type Runner struct {
	Lookup  func(name string) (string, error) // returns a secret, called only for those that a template uses
	HideEnv []string                          // variables that hurl must not see
	Stdout  io.Writer                         // pass the real stdout, so that hurl can detect a terminal
	Stderr  io.Writer
}

// Run sends the request and prints the response. If hurl fails, the error is an
// *exec.ExitError, and hurl has already explained the problem on Stderr.
func (r Runner) Run(ctx context.Context, req Request) error {
	templates, err := fs.Sub(embedded, "templates")
	if err != nil {
		return err
	}
	return r.run(ctx, templates, req)
}

// Fetch sends the request and decodes the data of the GraphQL response into out.
func (r Runner) Fetch(ctx context.Context, req Request, out any) error {
	templates, err := fs.Sub(embedded, "templates")
	if err != nil {
		return err
	}
	return r.fetch(ctx, templates, req, out)
}

func (r Runner) fetch(ctx context.Context, templates fs.FS, req Request, out any) error {
	var body bytes.Buffer
	r.Stdout, req.Color = &body, ColorNever
	if err := r.run(ctx, templates, req); err != nil {
		return err
	}
	response := struct{ Data any }{out}
	if err := json.Unmarshal(body.Bytes(), &response); err != nil {
		return fmt.Errorf("cannot read the response of %s: %w", req.Template, err)
	}
	return nil
}

func (r Runner) run(ctx context.Context, templates fs.FS, req Request) error {
	// Look for hurl first, so that a missing hurl does not cost a password prompt.
	hurl, err := exec.LookPath("hurl")
	if err != nil {
		return errors.New("hurl is not on the PATH. Install it: https://hurl.dev/docs/installation.html")
	}
	text, secrets, err := render(templates, req, r.Lookup)
	if err != nil {
		return err
	}
	secretsFile, err := properties(secrets, "%s=%s\n")
	if err != nil {
		return err
	}
	// Without the quotes, hurl reads 007 as the number 7.
	varsFile, err := properties(req.Vars, "%s=\"%s\"\n")
	if err != nil {
		return err
	}

	args := []string{"--pretty", "--secrets-file", "/dev/fd/3", "--variables-file", "/dev/fd/4"}
	switch req.Color {
	case ColorAlways:
		args = append(args, "--color")
	case ColorNever:
		args = append(args, "--no-color")
	}
	cmd := exec.CommandContext(ctx, hurl, args...)
	cmd.Env = slices.DeleteFunc(os.Environ(), func(entry string) bool {
		name, _, _ := strings.Cut(entry, "=")
		return slices.Contains(r.HideEnv, name)
	})
	cmd.Stdin, cmd.Stdout, cmd.Stderr = strings.NewReader(text), r.Stdout, r.Stderr
	return runWithPipes(cmd, secretsFile, varsFile)
}

// render returns the text for hurl and the secrets that the text refers to. The
// text has only the names of the secrets. Hurl hides a value in its logs only if
// it gets the value as a secret, not if the value is part of the text.
func render(templates fs.FS, req Request, secret func(string) (string, error)) (string, map[string]string, error) {
	secrets := map[string]string{}
	file := req.Template + ".hurl"
	tmpl, err := template.New(file).
		Delims("<%", "%>").
		Option("missingkey=error").
		Funcs(template.FuncMap{"secret": func(name string) (string, error) {
			value, err := secret(name)
			if err != nil {
				return "", err
			}
			// Names have no underscore, so two names never give the same variable.
			variable := strings.ReplaceAll(name, "/", "__")
			secrets[variable] = value
			return "{{" + variable + "}}", nil
		}}).
		ParseFS(templates, file)
	if err != nil {
		return "", nil, err
	}
	var text strings.Builder
	if err := tmpl.Execute(&text, req.Data); err != nil {
		// Show the cause, for example "wrong password", without the template position.
		var execErr template.ExecError
		if errors.As(err, &execErr) {
			if cause := errors.Unwrap(execErr.Err); cause != nil {
				err = cause
			}
		}
		return "", nil, err
	}
	return text.String(), secrets, nil
}

func properties(values map[string]string, format string) (string, error) {
	var out strings.Builder
	for _, name := range slices.Sorted(maps.Keys(values)) {
		if strings.ContainsAny(values[name], "\r\n") {
			return "", fmt.Errorf("the value of %s must be one line", name)
		}
		fmt.Fprintf(&out, format, name, values[name])
	}
	return out.String(), nil
}

// runWithPipes gives each content to the command as a file, from /dev/fd/3 on.
// Unlike a temporary file, an argument or a variable, only the command sees it.
func runWithPipes(cmd *exec.Cmd, contents ...string) error {
	var writers []*os.File
	defer func() {
		for _, f := range append(cmd.ExtraFiles, writers...) {
			f.Close()
		}
	}()
	for range contents {
		r, w, err := os.Pipe()
		if err != nil {
			return err
		}
		cmd.ExtraFiles, writers = append(cmd.ExtraFiles, r), append(writers, w)
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	for i, content := range contents {
		cmd.ExtraFiles[i].Close() // the command has its own copy
		go func() {
			io.WriteString(writers[i], content) // fails if hurl stops early, and Wait reports that
			writers[i].Close()
		}()
	}
	return cmd.Wait()
}
