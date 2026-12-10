package main

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/oneo-me/nsgo-agio/agent"
	"github.com/oneo-me/nsgo-agio/host"
)

// Fake kilns: one that runs, as `kiln help` succeeds, one failing whatever it runs, and a file that is no program.
const (
	kilnRuns     = "#!/bin/sh\n[ \"$1\" = help ] && exit 0\nexit 2\n"
	kilnFails    = "#!/bin/sh\necho 'kiln: broken' >&2\nexit 1\n"
	kilnNotAKiln = "not a program"
)

// fakeKiln makes a folder holding a kiln running script, an executable unless script is kilnNotAKiln.
func fakeKiln(t *testing.T, script string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("fake kilns are shell scripts")
	}
	dir := t.TempDir()
	mode := os.FileMode(0o755)
	if script == kilnNotAKiln {
		mode = 0o644
	}
	if err := os.WriteFile(filepath.Join(dir, "kiln"), []byte(script), mode); err != nil {
		t.Fatal(err)
	}
	return dir
}

// Relative folders are never searched, so a project the app runs in cannot plant a kiln.
func TestKilnDirsFollowTheBundleThePathAndGo(t *testing.T) {
	sep := string(filepath.ListSeparator)
	root := t.TempDir()
	at := func(p ...string) string { return filepath.Join(append([]string{root}, p...)...) }
	env := []string{"PATH=" + at("a") + sep + sep + "." + sep + "bin" + sep + at("b"), "GOBIN=" + at("gobin"), "GOPATH=" + at("p1") + sep + "rel" + sep + at("p2")}
	got := kilnDirs(at("app", "bin"), env, at("home"))
	want := []string{at("app", "bin"), at("a"), at("b"), at("gobin"), at("p1", "bin"), at("p2", "bin"), at("home", "go", "bin")}
	if !slices.Equal(got, want) {
		t.Fatalf("dirs = %q, want %q", got, want)
	}
	if got := kilnDirs("", nil, ""); len(got) != 0 {
		t.Fatalf("dirs without places = %q", got)
	}
}

func TestFindKiln(t *testing.T) {
	runs, fails, broken, empty := fakeKiln(t, kilnRuns), fakeKiln(t, kilnFails), fakeKiln(t, kilnNotAKiln), t.TempDir()
	path := func(dir string) string { return filepath.Join(dir, "kiln") }
	for _, c := range []struct {
		name string
		dirs []string
		want kilnFound
	}{
		{"the bundled kiln first", []string{runs, fakeKiln(t, kilnRuns)}, kilnFound{kilnReady, path(runs)}},
		{"a kiln that runs after others", []string{fails, empty, broken, runs}, kilnFound{kilnReady, path(runs)}},
		{"none", []string{empty, fails, broken}, kilnFound{status: kilnMissing}},
	} {
		if got := findKiln(context.Background(), c.dirs, nil); got != c.want {
			t.Errorf("%s: found %+v, want %+v", c.name, got, c.want)
		}
	}
}

func TestKilnPathFollowsWhereKilnWasFound(t *testing.T) {
	sep := string(filepath.ListSeparator)
	if got, want := kilnPath("/app/bin", "/app/bin"), "/app/bin"+sep+agent.InheritedPath; got != want {
		t.Errorf("the bundled kiln's PATH = %q, want %q", got, want)
	}
	if got, want := kilnPath("/home/go/bin", "/app/bin"), agent.InheritedPath+sep+"/home/go/bin"; got != want {
		t.Errorf("the user's kiln's PATH = %q, want %q", got, want)
	}
	if got, want := kilnPath("/home/go/bin", ""), agent.InheritedPath+sep+"/home/go/bin"; got != want {
		t.Errorf("PATH without a bundle = %q, want %q", got, want)
	}
}

// recording is a scripted agent keeping what each of its sessions was offered.
type recording struct {
	*scripted
	mu      sync.Mutex
	offered []agent.StartOptions
}

func (d *recording) Start(o agent.StartOptions, onEvent func(agent.Event), onExit func(error)) (agent.Session, agent.Info, error) {
	d.mu.Lock()
	d.offered = append(d.offered, o)
	d.mu.Unlock()
	return d.scripted.Start(o, onEvent, onExit)
}

// started is what the first session was offered, once one started.
func (d *recording) started() (agent.StartOptions, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if len(d.offered) == 0 {
		return agent.StartOptions{}, false
	}
	return d.offered[0], true
}

// kilnApp starts the app whose login environment is env, with the recording agent.
func kilnApp(t *testing.T, env []string, d *recording, opts ...nsgotest.Option) *nsgotest.App {
	home := t.TempDir()
	return nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return root(cx, host.Options{Env: env, Home: home, Tools: []agent.Tool{agent.Claude}, Drivers: map[agent.Tool]agent.Driver{agent.Claude: d}})
	}, append([]nsgotest.Option{nsgotest.Size(1280, 800)}, opts...)...)
}

// goBin is a login environment where go install puts programs in dir, off the PATH.
func goBin(dir string) []string { return []string{"PATH=", "GOBIN=" + dir} }

// kept waits until the app keeps path as the kiln found, or none for "".
func kept(t *testing.T, app *nsgotest.App, path string) {
	t.Helper()
	app.WaitUntil(10*time.Second, func() bool { v, _ := app.Storage().GetItem(keyKilnPath); return v == path })
}

// offeredPath sends a message in a new folder's conversation and returns the PATH its agent was given, "" for its own.
func offeredPath(t *testing.T, app *nsgotest.App, d *recording) string {
	t.Helper()
	shown.openFolder(folder(t, "alpha"))
	send(app, "Draw a 3D mug")
	var o agent.StartOptions
	app.WaitUntil(10*time.Second, func() bool { var ok bool; o, ok = d.started(); return ok })
	return o.Env["PATH"]
}

func TestTheAssistantIsOfferedTheKilnFound(t *testing.T) {
	dir := fakeKiln(t, kilnRuns)
	d := &recording{scripted: &scripted{}}
	app := kilnApp(t, goBin(dir), d)
	kept(t, app, filepath.Join(dir, "kiln"))
	if path := offeredPath(t, app, d); path != agent.InheritedPath+string(filepath.ListSeparator)+dir {
		t.Fatalf("PATH = %q, want kiln's folder after the agent's", path)
	}
}

// A kiln on the agents' own PATH needs no entry, which would only repeat it.
func TestTheAssistantRunsTheKilnOnItsPath(t *testing.T) {
	dir := fakeKiln(t, kilnRuns)
	d := &recording{scripted: &scripted{}}
	app := kilnApp(t, []string{"PATH=" + dir}, d)
	kept(t, app, filepath.Join(dir, "kiln"))
	if path := offeredPath(t, app, d); path != "" {
		t.Fatalf("PATH = %q, want the agent's own", path)
	}
}

func TestTheAssistantIsNotOfferedKilnTurnedOff(t *testing.T) {
	d := &recording{scripted: &scripted{}}
	dir := fakeKiln(t, kilnRuns)
	app := kilnApp(t, goBin(dir), d, nsgotest.Storage(map[string]string{keyKiln: "off"}))
	kept(t, app, filepath.Join(dir, "kiln"))
	if path := offeredPath(t, app, d); path != "" {
		t.Fatalf("kiln turned off was offered: PATH %q", path)
	}
}

func TestTheAssistantIsNotOfferedAKilnThatFails(t *testing.T) {
	d := &recording{scripted: &scripted{}}
	app := kilnApp(t, goBin(fakeKiln(t, kilnFails)), d, nsgotest.Storage(map[string]string{keyKilnPath: "/gone/kiln"}))
	kept(t, app, "")
	if path := offeredPath(t, app, d); path != "" {
		t.Fatalf("a failing kiln was offered: PATH %q", path)
	}
}

func TestSettingsTurnKilnOff(t *testing.T) {
	dir := fakeKiln(t, kilnRuns)
	d := &recording{scripted: &scripted{}}
	app := kilnApp(t, goBin(dir), d)
	app.Press("id:open-settings")
	app.WaitFor("id:settings", time.Second)
	app.Press("id:settings-nav-models")
	app.WaitFor(`id:settings-models-kiln >> text:"Using `+homeRelative(filepath.Join(dir, "kiln"))+`"`, 10*time.Second)
	if len(app.Query("id:settings-models-kiln-install")) != 0 {
		t.Fatal("the settings offer to install the kiln found")
	}
	app.Press("id:kiln-switch")
	if v, _ := app.Storage().GetItem(keyKiln); v != "off" {
		t.Fatalf("kiln = %q, want off", v)
	}
	app.Press("id:kiln-switch")
	if _, ok := app.Storage().GetItem(keyKiln); ok {
		t.Fatal("kiln turned back on is still stored off")
	}
	app.Press("id:kiln-switch")
	app.Key("escape")
	app.WaitUntil(time.Second, func() bool { return len(app.Query("id:settings")) == 0 })
	if path := offeredPath(t, app, d); path != "" {
		t.Fatalf("kiln turned off was offered: PATH %q", path)
	}
}

func TestSettingsTellHowToInstallKiln(t *testing.T) {
	for _, c := range []struct{ language, missing, using string }{
		{"en", "Kiln is not installed", "Using %s"},
		{"zh-Hans", "未安装 Kiln", "正在使用 %s"},
	} {
		t.Run(c.language, func(t *testing.T) {
			dir := fakeKiln(t, kilnFails)
			app := kilnApp(t, goBin(dir), &recording{scripted: &scripted{}}, nsgotest.Storage(map[string]string{keyLanguage: c.language}))
			app.Press("id:open-settings")
			app.WaitFor("id:settings", time.Second)
			app.Press("id:settings-nav-models")
			app.WaitFor("id:settings-models-kiln >> text:"+c.missing, 10*time.Second)
			app.WaitFor("id:settings-models-kiln-install >> text:"+kilnInstall, time.Second)
			app.WaitFor("id:settings-models-kiln-source >> id:kiln-source", time.Second)
			app.Press("id:kiln-copy")
			if app.Clipboard != kilnInstall {
				t.Fatalf("clipboard = %q", app.Clipboard)
			}
			// Looking again after installing one finds it.
			if err := os.WriteFile(filepath.Join(dir, "kiln"), []byte(kilnRuns), 0o755); err != nil {
				t.Fatal(err)
			}
			app.Press("id:kiln-refresh")
			app.WaitFor(`id:settings-models-kiln >> text:"`+strings.Replace(c.using, "%s", homeRelative(filepath.Join(dir, "kiln")), 1)+`"`, 10*time.Second)
			app.WaitUntil(time.Second, func() bool { return len(app.Query("id:settings-models-kiln-install")) == 0 })
		})
	}
}
