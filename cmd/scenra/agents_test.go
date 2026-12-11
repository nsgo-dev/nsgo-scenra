package main

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/oneo-me/nsgo-agio/agent"
)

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

// A new conversation's agent finds the app itself as kiln first on its PATH, linked in the app's cache folder, and the agent's own PATH after it.
func TestTheAssistantRunsTheAppAsKiln(t *testing.T) {
	d := &recording{scripted: &scripted{}}
	var cache string
	app := testRootWith(t, d)
	a := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		cache = cx.CacheDir()
		return app(cx)
	}, nsgotest.Size(1280, 800))
	shown.openFolder(folder(t, "alpha"))
	send(a, "Draw a 3D mug")
	var o agent.StartOptions
	a.WaitUntil(10*time.Second, func() bool { var ok bool; o, ok = d.started(); return ok })
	sep := string(filepath.ListSeparator)
	bin, rest, _ := strings.Cut(o.Env["PATH"], sep)
	if filepath.Dir(bin) != filepath.Join(cache, "kiln") || rest != agent.InheritedPath {
		t.Fatalf("PATH = %q, want a folder of %s before the agent's own", o.Env["PATH"], filepath.Join(cache, "kiln"))
	}
	entries, err := os.ReadDir(bin)
	if err != nil || len(entries) == 0 || !strings.HasPrefix(strings.ToLower(entries[0].Name()), "kiln") {
		t.Fatalf("%s holds %v (%v), want kiln", bin, entries, err)
	}
	for _, s := range o.Skills {
		if filepath.Base(s) == "kiln" {
			t.Errorf("the agent was offered a kiln skill %s, which kiln skill prints instead", s)
		}
	}
}
