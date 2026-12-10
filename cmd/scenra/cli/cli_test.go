package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/oneo-me/nsgo-agio/mcp"

	"github.com/oneo-me/nsgo-scenra/scenraview"
)

// sessionsIn points Dir at a folder of the test's and returns it.
func sessionsIn(t *testing.T) string {
	dir := filepath.Join(t.TempDir(), "control")
	old := Dir
	Dir = func() (string, error) { return dir, nil }
	t.Cleanup(func() { Dir = old })
	return dir
}

// app publishes a control server whose tools call answers, standing in for the running app, and returns what it was called with.
func app(t *testing.T, call func(ctx context.Context, name string, args json.RawMessage) (string, bool)) *[]map[string]any {
	var calls []map[string]any
	var tools []mcp.Tool
	for _, name := range []string{ToolTabs, scenraview.ToolView, scenraview.ToolLayout, scenraview.ToolImage} {
		tools = append(tools, mcp.Tool{Name: name, InputSchema: map[string]any{"type": "object"}})
	}
	srv, err := mcp.Listen(mcp.Options{Name: "fake", Tools: tools, Call: func(ctx context.Context, name string, args json.RawMessage) (string, bool) {
		var a map[string]any
		json.Unmarshal(args, &a)
		a["tool"] = name
		calls = append(calls, a)
		return call(ctx, name, args)
	}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { srv.Close() })
	m := srv.Agent()
	remove, err := Publish(Session{PID: os.Getpid(), URL: m.URL, Token: strings.TrimPrefix(m.Headers["Authorization"], "Bearer "), Development: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(remove)
	return &calls
}

// runCLI runs the command line with args and returns its exit code and what it wrote.
func runCLI(args ...string) (int, string, string) {
	var out, errOut bytes.Buffer
	code := Run(args, &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestPublishWritesForTheUserAlone(t *testing.T) {
	dir := sessionsIn(t)
	remove, err := Publish(Session{PID: os.Getpid(), URL: "http://127.0.0.1:1/mcp", Token: "secret", Development: true})
	if err != nil {
		t.Fatal(err)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 || !strings.HasPrefix(entries[0].Name(), strconv.Itoa(os.Getpid())+"-") || filepath.Ext(entries[0].Name()) != ".json" {
		t.Fatalf("published %v", entries)
	}
	path := filepath.Join(dir, entries[0].Name())
	if runtime.GOOS != "windows" {
		if info, _ := os.Stat(dir); info.Mode().Perm() != 0o700 {
			t.Fatalf("the folder's mode is %v", info.Mode().Perm())
		}
		if info, _ := os.Stat(path); info.Mode().Perm() != 0o600 {
			t.Fatalf("the file's mode is %v", info.Mode().Perm())
		}
	}
	var s Session
	data, _ := os.ReadFile(path)
	if json.Unmarshal(data, &s) != nil || s.Token != "secret" || s.PID != os.Getpid() || !s.Development {
		t.Fatalf("published %s", data)
	}
	remove()
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Fatalf("left %v", entries)
	}
}

func TestNoAppIsUnreachable(t *testing.T) {
	dir := sessionsIn(t)
	if code, _, errOut := runCLI("view"); code != ExitUnreachable || !strings.Contains(errOut, "not running") {
		t.Fatalf("view without sessions = %d %q", code, errOut)
	}
	// A session whose process is gone goes; one whose server does not answer stays, as its app may be starting or closing.
	os.MkdirAll(dir, 0o700)
	gone := filepath.Join(dir, "gone.json")
	os.WriteFile(gone, []byte(`{"pid":2147483646,"url":"http://127.0.0.1:1/mcp","token":"x"}`), 0o600)
	quiet := filepath.Join(dir, "quiet.json")
	os.WriteFile(quiet, []byte(`{"pid":`+strconv.Itoa(os.Getpid())+`,"url":"http://127.0.0.1:1/mcp","token":"x"}`), 0o600)
	if code, out, _ := runCLI("tabs", "--json"); code != ExitUnreachable || !strings.Contains(out, "Scenra is not running, or did not answer") {
		t.Fatalf("tabs of no app answering = %d %q", code, out)
	}
	if _, err := os.Stat(gone); !os.IsNotExist(err) {
		t.Fatal("the session of a process gone stays")
	}
	if _, err := os.Stat(quiet); err != nil {
		t.Fatal("the session of a live process went")
	}
}

func TestTheCommandsCallTheApp(t *testing.T) {
	sessionsIn(t)
	wd, _ := os.Getwd()
	png := filepath.Join(t.TempDir(), "rendered.png")
	os.WriteFile(png, []byte("png"), 0o600)
	calls := app(t, func(_ context.Context, name string, args json.RawMessage) (string, bool) {
		switch name {
		case ToolTabs:
			return `[{"id":"1a2b3c4d","folder":"/p/alpha","file":"/p/alpha/home.scenra","shown":true,"unsaved":true},{"id":"5e6f7a8b","folder":"/p/beta","working":true}]`, false
		case scenraview.ToolImage:
			return "Rendered home.scenra (10×10 points) to " + png + ". Read this PNG file to inspect it.", false
		case scenraview.ToolLayout:
			return "error: no such design", true
		}
		return "The open folder is /p/alpha; the paths below are relative to it.\n", false
	})
	if code, out, _ := runCLI("tabs"); code != ExitOK || out != "* 1a2b3c4d  /p/alpha  home.scenra  (unsaved)\n  5e6f7a8b  /p/beta  (agent working)\n" {
		t.Fatalf("tabs = %d %q", code, out)
	}
	var tabs []Tab
	if code, out, _ := runCLI("tabs", "--json"); code != ExitOK || json.Unmarshal([]byte(out), &tabs) != nil || len(tabs) != 2 || !tabs[1].Working {
		t.Fatalf("tabs --json = %d %q", code, out)
	}
	if code, out, _ := runCLI("view", "--notes", "none", "--folder", "."); code != ExitOK || !strings.HasPrefix(out, "The open folder is /p/alpha") {
		t.Fatalf("view = %d %q", code, out)
	}
	if c := (*calls)[len(*calls)-1]; c["notes"] != "none" || c["folder"] != wd || c["cwd"] != wd {
		t.Fatalf("view called with %v", c)
	}
	// A file there names its tab by its absolute path; one that is not is relative to the tab's project.
	if code, _, errOut := runCLI("layout", "cli.go", "--design", "login", "--depth", "0", "--tab", "1a2b3c4d"); code != ExitFailed || errOut != "error: no such design\n" {
		t.Fatalf("layout = %d %q", code, errOut)
	}
	if c := (*calls)[len(*calls)-1]; c["path"] != filepath.Join(wd, "cli.go") || c["design"] != "login" || c["depth"] != float64(0) || c["tab"] != "1a2b3c4d" {
		t.Fatalf("layout called with %v", c)
	}
	if code, out, _ := runCLI("layout", "views/home.scenra", "--json"); code != ExitFailed || !strings.Contains(out, `"error": "error: no such design"`) {
		t.Fatalf("layout --json = %d %q", code, out)
	}
	if c := (*calls)[len(*calls)-1]; c["path"] != "views/home.scenra" || c["depth"] != nil || c["design"] != nil {
		t.Fatalf("layout called with %v", c)
	}
	// An image goes where -o says, and the app's copy goes.
	out := filepath.Join(t.TempDir(), "out.png")
	if code, text, _ := runCLI("image", "home.scenra", "-o", out, "--json"); code != ExitOK || !strings.Contains(text, `"path": "`+out+`"`) {
		t.Fatalf("image = %d %q", code, text)
	}
	if data, _ := os.ReadFile(out); string(data) != "png" {
		t.Fatalf("wrote %q", data)
	}
	if _, err := os.Stat(png); !os.IsNotExist(err) {
		t.Fatal("the app's copy stays")
	}
}

func TestSlowAppsTimeOut(t *testing.T) {
	sessionsIn(t)
	app(t, func(ctx context.Context, _ string, _ json.RawMessage) (string, bool) {
		<-ctx.Done()
		return "", true
	})
	start := time.Now()
	if code, _, errOut := runCLI("view", "--timeout", "100ms"); code != ExitTimeout || !strings.Contains(errOut, "did not answer within 100ms") || time.Since(start) > 5*time.Second {
		t.Fatalf("view of a slow app = %d %q", code, errOut)
	}
}

func TestCheckNeedsNoApp(t *testing.T) {
	sessionsIn(t)
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "good.scenra"), []byte("design\ntext \"Hi\"\n"), 0o644)
	if code, out, _ := runCLI("check", dir); code != ExitOK || !strings.Contains(out, "No problems found.") {
		t.Fatalf("check of a good folder = %d %q", code, out)
	}
	os.WriteFile(filepath.Join(dir, "bad.scenra"), []byte("design\ntext \"x\" class=\"bg-nope\"\n"), 0o644)
	if code, out, _ := runCLI("check", filepath.Join(dir, "bad.scenra")); code != ExitFailed || !strings.Contains(out, "bg-nope") {
		t.Fatalf("check of a bad file = %d %q", code, out)
	}
	var results []struct {
		Path     string
		Problems bool
		Error    string
	}
	if code, out, _ := runCLI("check", "--json", filepath.Join(dir, "good.scenra"), filepath.Join(dir, "gone")); code != ExitFailed || json.Unmarshal([]byte(out), &results) != nil ||
		len(results) != 2 || results[0].Problems || results[1].Error == "" {
		t.Fatalf("check --json = %d %q", code, out)
	}
}

func TestUsage(t *testing.T) {
	sessionsIn(t)
	if _, ok := Main([]string{"/some/folder"}); ok {
		t.Fatal("a path is taken for a command")
	}
	if _, ok := Main(nil); ok {
		t.Fatal("no arguments are taken for a command")
	}
	for _, c := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"help"}, ExitOK, "scenra <command>"},
		{[]string{"help", "layout"}, ExitOK, "-depth"},
		{[]string{"view", "-h"}, ExitOK, ""},
		{[]string{"nope"}, ExitUsage, "no command nope"},
		{[]string{"view", "extra"}, ExitUsage, "takes no arguments"},
		{[]string{"layout"}, ExitUsage, "takes one FILE"},
		{[]string{"view", "--nope"}, ExitUsage, "flag provided but not defined"},
		{[]string{"check"}, ExitUsage, "takes a folder or file"},
	} {
		code, out, errOut := runCLI(c.args...)
		if code != c.code || !strings.Contains(out+errOut, c.want) {
			t.Fatalf("%v = %d %q %q", c.args, code, out, errOut)
		}
	}
}
