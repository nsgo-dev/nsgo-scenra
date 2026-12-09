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

// Fake kilns: one serving mcp, as `kiln help mcp` succeeds, and one from before it, which answers as an unknown command.
const (
	kilnServing  = "#!/bin/sh\n[ \"$1 $2\" = \"help mcp\" ] && exit 0\nexit 2\n"
	kilnOlder    = "#!/bin/sh\necho 'kiln help: unknown command \"mcp\"' >&2\nexit 2\n"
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

func TestKilnDirsFollowTheBundleThePathAndGo(t *testing.T) {
	sep := string(filepath.ListSeparator)
	env := []string{"PATH=/a" + sep + sep + "/b", "GOBIN=/gobin", "GOPATH=/p1" + sep + "/p2"}
	got := kilnDirs("/app/bin", env, "/home")
	want := []string{"/app/bin", "/a", "/b", "/gobin", filepath.Join("/p1", "bin"), filepath.Join("/p2", "bin"), filepath.Join("/home", "go", "bin")}
	if !slices.Equal(got, want) {
		t.Fatalf("dirs = %q, want %q", got, want)
	}
	if got := kilnDirs("", nil, ""); len(got) != 0 {
		t.Fatalf("dirs without places = %q", got)
	}
}

func TestFindKiln(t *testing.T) {
	serving, older, broken, empty := fakeKiln(t, kilnServing), fakeKiln(t, kilnOlder), fakeKiln(t, kilnNotAKiln), t.TempDir()
	path := func(dir string) string { return filepath.Join(dir, "kiln") }
	for _, c := range []struct {
		name string
		dirs []string
		want kilnFound
	}{
		{"the bundled kiln first", []string{serving, fakeKiln(t, kilnServing)}, kilnFound{kilnReady, path(serving)}},
		{"a serving kiln after an older one", []string{older, empty, serving}, kilnFound{kilnReady, path(serving)}},
		{"an older kiln alone", []string{empty, older, broken}, kilnFound{kilnOutdated, path(older)}},
		{"none", []string{empty, broken}, kilnFound{status: kilnMissing}},
	} {
		if got := findKiln(context.Background(), c.dirs, nil); got != c.want {
			t.Errorf("%s: found %+v, want %+v", c.name, got, c.want)
		}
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

// kilnApp starts the app whose login PATH is path, with the recording agent.
func kilnApp(t *testing.T, path string, d *recording, opts ...nsgotest.Option) *nsgotest.App {
	home := t.TempDir()
	return nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return root(cx, host.Options{Env: []string{"PATH=" + path}, Home: home, Tools: []agent.Tool{agent.Claude}, Drivers: map[agent.Tool]agent.Driver{agent.Claude: d}})
	}, append([]nsgotest.Option{nsgotest.Size(1280, 800)}, opts...)...)
}

// kept waits until the app keeps path as the kiln found, or none for "".
func kept(t *testing.T, app *nsgotest.App, path string) {
	t.Helper()
	app.WaitUntil(10*time.Second, func() bool { v, _ := app.Storage().GetItem(keyKilnPath); return v == path })
}

// offeredKiln sends a message in a new folder's conversation and returns the kiln server its agent was offered, and its PATH.
func offeredKiln(t *testing.T, app *nsgotest.App, d *recording) (*agent.MCPServer, string) {
	t.Helper()
	shown.openFolder(folder(t, "alpha"))
	send(app, "Draw a 3D mug")
	var o agent.StartOptions
	app.WaitUntil(5*time.Second, func() bool { var ok bool; o, ok = d.started(); return ok })
	i := slices.IndexFunc(o.MCPServers, func(m agent.MCPServer) bool { return m.Name == kilnServer })
	if i < 0 {
		return nil, o.Env["PATH"]
	}
	return &o.MCPServers[i], o.Env["PATH"]
}

func TestTheAssistantIsOfferedTheKilnFound(t *testing.T) {
	dir := fakeKiln(t, kilnServing)
	d := &recording{scripted: &scripted{}}
	app := kilnApp(t, dir, d)
	kept(t, app, filepath.Join(dir, "kiln"))
	server, path := offeredKiln(t, app, d)
	if server == nil {
		t.Fatal("the agent was not offered kiln")
	}
	if server.Command != filepath.Join(dir, "kiln") || !slices.Equal(server.Args, []string{"mcp"}) {
		t.Fatalf("kiln server = %+v", *server)
	}
	if path != agent.InheritedPath+string(filepath.ListSeparator)+dir {
		t.Fatalf("PATH = %q, want kiln's folder after the agent's", path)
	}
}

func TestTheAssistantIsNotOfferedKilnTurnedOff(t *testing.T) {
	d := &recording{scripted: &scripted{}}
	dir := fakeKiln(t, kilnServing)
	app := kilnApp(t, dir, d, nsgotest.Storage(map[string]string{keyKiln: "off"}))
	kept(t, app, filepath.Join(dir, "kiln"))
	if server, path := offeredKiln(t, app, d); server != nil || path != "" {
		t.Fatalf("kiln turned off was offered: %+v, PATH %q", server, path)
	}
}

func TestTheAssistantIsNotOfferedAnOlderKiln(t *testing.T) {
	d := &recording{scripted: &scripted{}}
	app := kilnApp(t, fakeKiln(t, kilnOlder), d, nsgotest.Storage(map[string]string{keyKilnPath: "/gone/kiln"}))
	kept(t, app, "")
	if server, _ := offeredKiln(t, app, d); server != nil {
		t.Fatalf("an older kiln was offered: %+v", server)
	}
}

func TestSettingsTurnKilnOff(t *testing.T) {
	dir := fakeKiln(t, kilnServing)
	d := &recording{scripted: &scripted{}}
	app := kilnApp(t, dir, d)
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
	if server, _ := offeredKiln(t, app, d); server != nil {
		t.Fatalf("kiln turned off was offered: %+v", server)
	}
}

func TestSettingsTellHowToInstallKiln(t *testing.T) {
	for _, c := range []struct{ language, older, missing string }{
		{"en", "The Kiln at %s is too old to serve the assistant", "Kiln is not installed"},
		{"zh-Hans", "%s 处的 Kiln 版本过旧，无法供助手使用", "未安装 Kiln"},
	} {
		t.Run(c.language, func(t *testing.T) {
			older := fakeKiln(t, kilnOlder)
			app := kilnApp(t, older, &recording{scripted: &scripted{}}, nsgotest.Storage(map[string]string{keyLanguage: c.language}))
			app.Press("id:open-settings")
			app.WaitFor("id:settings", time.Second)
			app.Press("id:settings-nav-models")
			app.WaitFor(`id:settings-models-kiln >> text:"`+strings.Replace(c.older, "%s", homeRelative(filepath.Join(older, "kiln")), 1)+`"`, 10*time.Second)
			app.WaitFor("id:settings-models-kiln-install >> text:"+kilnInstall, time.Second)
			app.WaitFor("id:settings-models-kiln-source >> id:kiln-source", time.Second)
			app.Press("id:kiln-copy")
			if app.Clipboard != kilnInstall {
				t.Fatalf("clipboard = %q", app.Clipboard)
			}
			// Looking again after the old kiln went finds none.
			os.Remove(filepath.Join(older, "kiln"))
			app.Press("id:kiln-refresh")
			app.WaitFor("id:settings-models-kiln >> text:"+c.missing, 5*time.Second)
			app.WaitFor("id:settings-models-kiln-install", time.Second)
		})
	}
}
