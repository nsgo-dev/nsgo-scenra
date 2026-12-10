package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/nsgotest"

	"github.com/oneo-me/nsgo-scenra/cmd/scenra/cli"
)

// runCLI runs the command line with args while app runs, and returns its exit code and what it wrote.
func runCLI(app *nsgotest.App, args ...string) (int, string, string) {
	var out, errOut bytes.Buffer
	done := make(chan int, 1)
	go func() { done <- cli.Run(args, &out, &errOut) }()
	var code int
	app.WaitUntil(10*time.Second, func() bool {
		select {
		case code = <-done:
			return true
		default:
			return false
		}
	})
	return code, out.String(), errOut.String()
}

func TestTheCommandLineReadsTheWindow(t *testing.T) {
	app := startApp(t, macOS)
	a, b := folder(t, "alpha"), folder(t, "beta")
	for _, dir := range []string{a, b} {
		if err := shown.openPath(filepath.Join(dir, "home.scenra")); err != nil {
			t.Fatal(err)
		}
	}
	app.WaitFor("design >> text:Welcome to beta", 5*time.Second)

	// The session is the user's alone.
	dir, _ := cli.Dir()
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Fatalf("sessions %v", entries)
	}
	if info, _ := os.Stat(filepath.Join(dir, entries[0].Name())); runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf("the session's mode is %v", info.Mode().Perm())
	}

	code, out, errOut := runCLI(app, "tabs", "--json")
	var tabs []cli.Tab
	if code != cli.ExitOK || json.Unmarshal([]byte(out), &tabs) != nil || len(tabs) != 2 {
		t.Fatalf("tabs = %d %q %q", code, out, errOut)
	}
	if tabs[0].Folder != a || tabs[0].Shown || tabs[0].File != filepath.Join(a, "home.scenra") || tabs[1].Folder != b || !tabs[1].Shown {
		t.Fatalf("tabs %+v", tabs)
	}
	if code, out, _ := runCLI(app, "tabs"); code != cli.ExitOK || !strings.Contains(out, "* "+tabs[1].ID+"  "+b+"  home.scenra\n") {
		t.Fatalf("tabs = %q", out)
	}
	// The working directory of the tests is in no tab, so the tab shown answers.
	if code, out, _ := runCLI(app, "view", "--notes", "none"); code != cli.ExitOK || !strings.Contains(out, "The open folder is "+b+";") || !strings.Contains(out, "home.scenra open") {
		t.Fatalf("view = %d %q", code, out)
	}
	if code, out, _ := runCLI(app, "view", "--folder", a); code != cli.ExitOK || !strings.Contains(out, "The open folder is "+a+";") {
		t.Fatalf("view --folder = %d %q", code, out)
	}
	if code, out, _ := runCLI(app, "view", "--tab", tabs[0].ID); code != cli.ExitOK || !strings.Contains(out, "The open folder is "+a+";") {
		t.Fatalf("view --tab = %d %q", code, out)
	}
	if code, _, errOut := runCLI(app, "view", "--tab", "0000"); code != cli.ExitFailed || !strings.Contains(errOut, "no Scenra tab 0000") {
		t.Fatalf("view of a tab not open = %d %q", code, errOut)
	}
	// A file names the tab holding it, hidden or not, which lays it out.
	if code, out, errOut := runCLI(app, "layout", filepath.Join(a, "home.scenra")); code != cli.ExitOK || !strings.Contains(out, "Welcome to alpha") {
		t.Fatalf("layout = %d %q %q", code, out, errOut)
	}
	if code, _, errOut := runCLI(app, "layout", filepath.Join(t.TempDir(), "x.scenra")); code != cli.ExitFailed || !strings.Contains(errOut, "no Scenra tab has a folder holding") {
		t.Fatalf("layout of a file in no tab = %d %q", code, errOut)
	}
}
