package scenraview

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/oneo-me/nsgo-agio/mcp"

	"github.com/oneo-me/nsgo-scenra/flowfile"
)

// await is what f returns, run on another goroutine while app runs.
func await[T any](app *nsgotest.App, f func() T) T {
	done := make(chan T, 1)
	go func() { done <- f() }()
	var v T
	app.WaitUntil(10*time.Second, func() bool {
		select {
		case v = <-done:
			return true
		default:
			return false
		}
	})
	return v
}

func TestControlNamesTheTab(t *testing.T) {
	srv, err := Listen()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { srv.Close() })
	outer := folderOfFiles(t, map[string]string{"home.scenra": "design\ntext \"Outer\"\n", "inner/home.scenra": "design\ntext \"Inner\"\n"})
	inner := filepath.Join(outer, "inner")
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(outer, link); err != nil {
		t.Fatal(err)
	}
	var a, b *Editor
	var ctl *Control
	var handled []string
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		acx := cx.Child()
		acx.Run(func() { a = New(acx, Options{Folder: outer}); srv.Attach(a) })
		bcx := cx.Child()
		bcx.Run(func() { b = New(bcx, Options{Folder: inner}); srv.Attach(b) })
		ctl, err = srv.Control(cx, ControlOptions{
			Tools: []mcp.Tool{{Name: "echo", InputSchema: map[string]any{"type": "object"}}},
			Handle: func(name string, args json.RawMessage, done func(string, bool)) {
				handled = append(handled, name)
				done("echo "+string(args), false)
			},
			Shown: func() *Editor { return a },
		})
		if err != nil {
			t.Fatal(err)
		}
		return core.View{}
	})
	openPath(t, app, a, filepath.Join(outer, "home.scenra"))
	call := func(tool string, args map[string]any) (string, bool) {
		t.Helper()
		type result struct {
			text   string
			failed bool
			err    error
		}
		r := await(app, func() result {
			text, failed, err := mcp.CallTool(context.Background(), ctl.Endpoint(), tool, args)
			return result{text, failed, err}
		})
		if r.err != nil {
			t.Fatalf("%s %v: %v", tool, args, r.err)
		}
		return r.text, r.failed
	}
	opened := func(dir string) string { return "The open folder is " + dir + ";" }
	for _, c := range []struct {
		args map[string]any
		want string
	}{
		{map[string]any{}, opened(outer)},
		{map[string]any{"tab": b.ID()}, opened(inner)},
		{map[string]any{"tab": b.ID(), "folder": outer}, opened(inner)},
		{map[string]any{"folder": link}, opened(outer)},
		{map[string]any{"path": filepath.Join(link, "inner", "home.scenra")}, opened(inner)},
		{map[string]any{"path": filepath.Join(outer, "home.scenra"), "cwd": inner}, opened(outer)},
		{map[string]any{"cwd": filepath.Join(inner, "not", "made")}, opened(inner)},
		{map[string]any{"cwd": t.TempDir()}, opened(outer)},
	} {
		if out, failed := call(ToolView, c.args); failed || !strings.Contains(out, c.want) {
			t.Fatalf("get_view %v = %q, want %q", c.args, out, c.want)
		}
	}
	for _, c := range []struct {
		args map[string]any
		want string
	}{
		{map[string]any{"tab": "0000"}, "no Scenra tab 0000"},
		{map[string]any{"folder": t.TempDir()}, "no Scenra tab has"},
		{map[string]any{"path": filepath.Join(t.TempDir(), "x.scenra")}, "no Scenra tab has a folder holding"},
	} {
		if out, failed := call(ToolView, c.args); !failed || !strings.Contains(out, c.want) {
			t.Fatalf("get_view %v = %q, want a failure %q", c.args, out, c.want)
		}
	}
	// An absolute path names the file in the tab's project, whichever name of the folder it is given by.
	if out, failed := call(ToolLayout, map[string]any{"tab": a.ID(), "path": filepath.Join(link, "home.scenra")}); !failed || !strings.Contains(out, "no workspace shows it") {
		t.Fatalf("get_layout of an absolute path = %q", out)
	}
	if out, failed := call(ToolLayout, map[string]any{"tab": a.ID(), "path": filepath.Join(t.TempDir(), "x.scenra")}); !failed || !strings.Contains(out, "is not in "+outer) {
		t.Fatalf("get_layout of a path outside = %q", out)
	}
	// The host's tools answer on the UI's goroutine; others are no tools.
	if out, failed := call("echo", map[string]any{"x": 1}); failed || out != `echo {"x":1}` || len(handled) != 1 {
		t.Fatalf("echo = %q, handled %v", out, handled)
	}
	if err := await(app, func() error {
		_, _, err := mcp.CallTool(context.Background(), ctl.Endpoint(), "nope", nil)
		return err
	}); err == nil || !strings.Contains(err.Error(), "unknown tool") {
		t.Fatalf("an unknown tool = %v", err)
	}

	// The view tells of changes the user has not saved.
	if out, _ := call(ToolView, map[string]any{"notes": NotesNone}); strings.Contains(out, "without saving") {
		t.Fatalf("a saved file is told unsaved: %s", out)
	}
	app.Post(func() {
		f, _ := flowfile.Parse("design\ntext \"Edited\"\n")
		a.shown().change(f, "")
	})
	if out, _ := call(ToolView, map[string]any{"notes": NotesNone}); !strings.Contains(out, "The user changed home.scenra without saving it") {
		t.Fatalf("unsaved changes go untold: %s", out)
	}
}

func TestCallsEndWhenTheirTabCloses(t *testing.T) {
	srv, err := Listen()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { srv.Close() })
	dir := folderOfFiles(t, map[string]string{"home.scenra": "design\n"})
	var ecx *core.Scope
	var e *Editor
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		ecx = cx.Child()
		// Attach ties to the scope running, as an app's tabs attach their editors.
		ecx.Run(func() { e = New(ecx, Options{Folder: dir}); srv.Attach(e) })
		return core.View{}
	})
	at, _ := srv.editor(e.ID())
	if out, failed := answer(context.Background(), at, "nope", nil); !failed || !strings.Contains(out, "no tool nope") {
		t.Fatalf("an unknown tool = %q", out)
	}
	app.Post(ecx.Dispose)
	app.Settle()
	// The call posted to the scope gone would otherwise wait for its caller to give up.
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	start := time.Now()
	out, failed := answer(ctx, at, ToolView, json.RawMessage(`{}`))
	if !failed || !strings.Contains(out, "closed before it answered") || time.Since(start) > 5*time.Second {
		t.Fatalf("a call of a closed tab = %q after %s", out, time.Since(start))
	}
	if _, missing := srv.editor(at.e.ID()); !strings.Contains(missing, "is open") {
		t.Fatalf("a closed tab is still attached: %q", missing)
	}
}
