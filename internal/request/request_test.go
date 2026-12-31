package request

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
)

const secretValue = `S3CRET="x"#y=z`

func fakeSecret(name string) (string, error) {
	if name != "linear/api-key" {
		return "", errors.New("no such secret")
	}
	return secretValue, nil
}

// server answers like Linear and records the last request.
type server struct {
	*httptest.Server
	status int
	reply  string
	auth   string
	body   struct {
		Query     string
		Variables map[string]any
	}
}

func newServer(t *testing.T) *server {
	t.Helper()
	if _, err := exec.LookPath("hurl"); err != nil {
		t.Skip("hurl is not on the PATH")
	}
	s := &server{status: http.StatusOK, reply: `{"data":{"issues":{"nodes":[{"identifier":"LOG-1","url":"https://linear.app/LOG-1"}]}}}`}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.auth = r.Header.Get("Authorization")
		data, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(data, &s.body); err != nil {
			t.Errorf("the body is not JSON: %v: %s", err, data)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(s.status)
		io.WriteString(w, s.reply)
	}))
	t.Cleanup(s.Close)
	return s
}

// template returns a real template that calls the test server.
func (s *server) template(t *testing.T, name string) fstest.MapFS {
	t.Helper()
	source, err := embedded.ReadFile("templates/" + name + ".hurl")
	if err != nil {
		t.Fatal(err)
	}
	const url = "https://api.linear.app/graphql"
	if !bytes.Contains(source, []byte(url)) {
		t.Fatal("the template has no Linear URL to replace")
	}
	return fstest.MapFS{name + ".hurl": {Data: bytes.ReplaceAll(source, []byte(url), []byte(s.URL))}}
}

// send runs the real linear_todos template against the test server.
func (s *server) send(t *testing.T, project string, color Color) (stdout, stderr string, err error) {
	t.Helper()
	templates := s.template(t, "linear_todos")
	var out, errOut bytes.Buffer
	r := Runner{Lookup: fakeSecret, HideEnv: []string{"HIDDEN_PASSWORD"}, Stdout: &out, Stderr: &errOut}
	err = r.run(context.Background(), templates, Request{
		Template: "linear_todos", Vars: map[string]string{"project": project}, Color: color,
	})
	return out.String(), errOut.String(), err
}

func TestLinearTodos(t *testing.T) {
	s := newServer(t)
	for _, project := range []string{"logbook", "007", "true", `a "quoted" \ name`, "{{project}}", "  spaces  ", "# é", ""} {
		out, errOut, err := s.send(t, project, ColorAuto)
		if err != nil {
			t.Fatalf("%q: %v: %s", project, err, errOut)
		}
		if s.auth != secretValue {
			t.Errorf("Authorization = %q, want %q", s.auth, secretValue)
		}
		if got := s.body.Variables["project"]; got != project {
			t.Errorf("project = %#v, want %q", got, project)
		}
		if !strings.Contains(out, "\n          \"identifier\": \"LOG-1\",\n") {
			t.Errorf("the output is not pretty: %s", out)
		}
	}
}

func TestFetch(t *testing.T) {
	s := newServer(t)
	fetch := func() (identifier, stderr string, err error) {
		var data struct {
			Issues struct{ Nodes []struct{ Identifier string } }
		}
		var errOut bytes.Buffer
		r := Runner{Lookup: fakeSecret, Stderr: &errOut}
		err = r.fetch(context.Background(), s.template(t, "linear_todos"), Request{
			Template: "linear_todos", Vars: map[string]string{"project": "logbook"}, Color: ColorAlways,
		}, &data)
		if len(data.Issues.Nodes) > 0 {
			identifier = data.Issues.Nodes[0].Identifier
		}
		return identifier, errOut.String(), err
	}
	if got, errOut, err := fetch(); err != nil || got != "LOG-1" {
		t.Errorf("got %q, %v: %s", got, err, errOut)
	}
	s.reply = `{"errors":[{"message":"bad project"}]}`
	var exit *exec.ExitError
	if _, errOut, err := fetch(); !errors.As(err, &exit) || !strings.Contains(errOut, "bad project") {
		t.Errorf("got %v, want the error of hurl: %s", err, errOut)
	}
}

// TestTemplates sends each template with and without its optional parts.
func TestTemplates(t *testing.T) {
	s := newServer(t)
	for _, test := range []struct {
		name string
		data any
		vars map[string]string
		want map[string]any
	}{
		{"linear_active", map[string]string{"Project": ""}, map[string]string{"project": ""}, nil},
		{"linear_active", map[string]string{"Project": "a \"b\""}, map[string]string{"project": "a \"b\""}, map[string]any{"project": "a \"b\""}},
		{"linear_done", map[string]string{"Project": ""}, map[string]string{"project": ""}, nil},
		{"linear_done", map[string]string{"Project": "logbook"}, map[string]string{"project": "logbook"}, map[string]any{"project": "logbook"}},
		{"linear_guess", map[string][]string{"IDs": {"LB-4", "LB-6"}}, map[string]string{"id0": "LB-4", "id1": "LB-6"}, map[string]any{"ids": []any{"LB-4", "LB-6"}}},
		{"linear_start", nil, map[string]string{"issue": "LB-4"}, map[string]any{"issue": "LB-4"}},
		{"linear_next", nil, map[string]string{"project": "logbook"}, map[string]any{"project": "logbook"}},
	} {
		s.body.Query, s.body.Variables = "", nil
		var errOut bytes.Buffer
		r := Runner{Lookup: fakeSecret, Stderr: &errOut}
		var data any
		if err := r.fetch(context.Background(), s.template(t, test.name), Request{Template: test.name, Data: test.data, Vars: test.vars}, &data); err != nil {
			t.Errorf("%s: %v: %s", test.name, err, errOut.String())
		}
		if len(s.body.Variables) != len(test.want) || len(test.want) > 0 && !reflect.DeepEqual(s.body.Variables, test.want) {
			t.Errorf("%s: variables = %v, want %v", test.name, s.body.Variables, test.want)
		}
		if strings.Count(s.body.Query, "{") != strings.Count(s.body.Query, "}") || strings.Contains(s.body.Query, "<%") {
			t.Errorf("%s: the query is broken: %s", test.name, s.body.Query)
		}
	}
}

func TestColor(t *testing.T) {
	s := newServer(t)
	for color, want := range map[Color]bool{ColorAuto: false, ColorNever: false, ColorAlways: true} {
		out, errOut, err := s.send(t, "logbook", color)
		if err != nil {
			t.Fatalf("%v: %s", err, errOut)
		}
		if got := strings.Contains(out, "\x1b["); got != want {
			t.Errorf("--color %s in a pipe: color = %v, want %v", color, got, want)
		}
	}
}

func TestAPIErrorFails(t *testing.T) {
	s := newServer(t)
	for _, test := range []struct {
		status int
		reply  string
		want   string
	}{
		{200, `{"errors":[{"message":"bad project"}]}`, "bad project"},
		{401, `{"errors":[{"message":"bad key"}]}`, "bad key"},
		{502, `<html>bad gateway</html>`, "502"},
	} {
		s.status, s.reply = test.status, test.reply
		_, errOut, err := s.send(t, "logbook", ColorAuto)
		var exit *exec.ExitError
		if !errors.As(err, &exit) || exit.ExitCode() != 4 {
			t.Errorf("%d: got %v, want exit code 4", test.status, err)
		}
		if !strings.Contains(errOut, test.want) {
			t.Errorf("%d: stderr does not contain %q: %s", test.status, test.want, errOut)
		}
	}
}

func TestVerboseLogHidesSecret(t *testing.T) {
	s := newServer(t)
	t.Setenv("HURL_VERBOSE", "1")
	_, errOut, err := s.send(t, "logbook", ColorNever)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(errOut, "Authorization: ***") || strings.Contains(errOut, "S3CRET") {
		t.Errorf("the log must hide the secret: %s", errOut)
	}
}

func TestRender(t *testing.T) {
	templates := fstest.MapFS{"x.hurl": {Data: []byte(`<% secret "linear/api-key" %> <% secret "linear/api-key" %> {{project}}<% if .Extra %> extra<% end %>`)}}
	text, secrets, err := render(templates, Request{Template: "x", Data: map[string]bool{"Extra": true}}, fakeSecret)
	if err != nil {
		t.Fatal(err)
	}
	if want := "{{linear__api-key}} {{linear__api-key}} {{project}} extra"; text != want {
		t.Errorf("text = %q, want %q", text, want)
	}
	if len(secrets) != 1 || secrets["linear__api-key"] != secretValue {
		t.Errorf("secrets = %v", secrets)
	}
}

func TestErrorsBeforeHurlStarts(t *testing.T) {
	templates := fstest.MapFS{"x.hurl": {Data: []byte(`<% secret "linear/api-key" %>`)}}
	fail := func(string) (string, error) { return "", errors.New("wrong password") }
	if _, _, err := render(templates, Request{Template: "x"}, fail); err == nil || err.Error() != "wrong password" {
		t.Errorf("got %v, want only the cause", err)
	}
	if _, err := properties(map[string]string{"project": "a\nother=b"}, "%s=%s\n"); err == nil {
		t.Error("a value with a line break must fail, because it can add a variable")
	}
}
