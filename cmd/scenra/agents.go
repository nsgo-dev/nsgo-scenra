package main

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	agio "github.com/oneo-me/nsgo-agio"
	"github.com/oneo-me/nsgo-agio/agent"
	"github.com/oneo-me/nsgo-agio/chatview"
	"github.com/oneo-me/nsgo-agio/host"

	"github.com/oneo-me/nsgo-scenra/cmd/scenra/models"
	"github.com/oneo-me/nsgo-scenra/scenraview"
)

// The storage keys of the agents and models the settings turned off, a
// line each.
const (
	keyDisabled       = "agents.disabled"
	keyDisabledModels = "agents.disabledModels"
)

// resourcesDir is where the app's resources are, which NSGo puts in the bundle's Contents/Resources on macOS and beside the executable elsewhere, as NSGo names that directory to no app; "" when the executable is unknown.
func resourcesDir() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	root := filepath.Dir(exe)
	if runtime.GOOS == "darwin" {
		root = filepath.Join(root, "..", "Resources")
	}
	return root
}

// skillDirs are the skills among the app's resources: scenra teaching the files, scenra-app working in the app, and scenra-3d authoring and displaying 3D models in Scenra; none when they are not there, as in tests. Kiln's own skill comes from its command line, as kiln skill prints it.
func skillDirs() []string {
	root := resourcesDir()
	if root == "" {
		return nil
	}
	var dirs []string
	for _, name := range []string{"scenra", "scenra-app", "scenra-3d"} {
		dir := filepath.Join(root, "skills", name)
		if _, err := os.Stat(filepath.Join(dir, "SKILL.md")); err == nil {
			dirs = append(dirs, dir)
		}
	}
	return dirs
}

// lines splits a stored list.
func lines(s string) []string {
	return slices.DeleteFunc(strings.Split(s, "\n"), func(s string) bool { return s == "" })
}

// startAgents runs the coding agents for the window's scope, offering each the scenra skills, the server telling what the user sees and the app itself as kiln, and keeps the agents and models turned off in the storage. opts.Drivers, when set, stands for the agent CLIs, as in tests.
func startAgents(cx *core.Scope, opts host.Options) (*chatview.Model, *scenraview.Server) {
	st := cx.Storage()
	disabled, _ := st.GetItem(keyDisabled)
	offModels, _ := st.GetItem(keyDisabledModels)
	for _, t := range lines(disabled) {
		opts.Disabled = append(opts.Disabled, agent.Tool(t))
	}
	opts.DisabledModels = lines(offModels)
	opts.Skills = append(opts.Skills, skillDirs()...)
	// The link is made off the window's goroutine, and conversations wait for it; without a cache directory, or when the link cannot be made, agents still model through the server.
	kiln := &kilnLink{done: make(chan struct{})}
	cache := cx.CacheDir()
	go func() {
		defer close(kiln.done)
		if cache == "" {
			return
		}
		bin, err := models.LinkKiln(filepath.Join(cache, "kiln"))
		if err != nil {
			fmt.Fprintf(os.Stderr, "scenra: agents get no kiln command: %v\n", err)
			return
		}
		kiln.dir = bin
	}()
	srv, err := scenraview.Listen()
	if err == nil {
		opts.MCPServers = append(opts.MCPServers, srv.Agent())
	}
	h := host.New(opts)
	cx.Cleanup(func() {
		// The link writes in the cache directory, which must not change after the app is gone.
		<-kiln.done
		h.Close()
		if srv != nil {
			srv.Close()
		}
	})
	m := chatview.Bind(cx, pathBackend{Host: h, kiln: kiln})
	cx.Effect(func() {
		var tools, keys []string
		for _, t := range m.State().Tools {
			if t.Disabled {
				tools = append(tools, string(t.Tool))
			}
			for _, id := range t.DisabledModels {
				keys = append(keys, agent.Key(t.Tool, id))
			}
		}
		core.Untracked(cx, func() bool {
			st.SetItem(keyDisabled, strings.Join(tools, "\n"))
			st.SetItem(keyDisabledModels, strings.Join(keys, "\n"))
			return true
		})
	})
	return m, srv
}

// kilnLink is the folder holding the agents' kiln, dir, once done closes; "" when there is none.
type kilnLink struct {
	done chan struct{}
	dir  string
}

// pathBackend is the host putting the kiln link's folder before the PATH of each conversation it creates, so its agent runs kiln as any other command. Agio fixes a conversation's environment when it is created and keeps it when the conversation resumes, and the agents' own PATH stays where agent.InheritedPath stands.
type pathBackend struct {
	*host.Host
	kiln *kilnLink
}

// Create implements agio.Backend, leaving a PATH the conversation sets its own.
func (b pathBackend) Create(c agio.Create) (string, error) {
	<-b.kiln.done
	if _, ok := c.Env["PATH"]; !ok && b.kiln.dir != "" {
		c.Env = maps.Clone(c.Env)
		if c.Env == nil {
			c.Env = map[string]string{}
		}
		c.Env["PATH"] = b.kiln.dir + string(filepath.ListSeparator) + agent.InheritedPath
	}
	return b.Host.Create(c)
}
