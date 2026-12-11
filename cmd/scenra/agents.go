package main

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/oneo-me/nsgo-agio/agent"
	"github.com/oneo-me/nsgo-agio/chatview"
	"github.com/oneo-me/nsgo-agio/host"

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

// skillDirs are the skills among the app's resources: scenra teaching the files, scenra-app working in the app, scenra-3d authoring and displaying 3D models in Scenra, and kiln using the Kiln CLI for capabilities beyond Scenra's built-in loop; none when they are not there, as in tests.
func skillDirs() []string {
	root := resourcesDir()
	if root == "" {
		return nil
	}
	var dirs []string
	for _, name := range []string{"scenra", "scenra-app", "scenra-3d", "kiln"} {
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

// startAgents runs the coding agents for the window's scope, offering each the scenra skill, the server telling what the user sees and kiln once found, and keeps the agents and models turned off in the storage. opts.Drivers, when set, stands for the agent CLIs, as in tests.
func startAgents(cx *core.Scope, opts host.Options) (*chatview.Model, *scenraview.Server, *kiln) {
	st := cx.Storage()
	disabled, _ := st.GetItem(keyDisabled)
	models, _ := st.GetItem(keyDisabledModels)
	for _, t := range lines(disabled) {
		opts.Disabled = append(opts.Disabled, agent.Tool(t))
	}
	opts.DisabledModels = lines(models)
	opts.Skills = append(opts.Skills, skillDirs()...)
	srv, err := scenraview.Listen()
	if err == nil {
		opts.MCPServers = append(opts.MCPServers, srv.Agent())
	}
	h := host.New(opts)
	cx.Cleanup(func() {
		h.Close()
		if srv != nil {
			srv.Close()
		}
	})
	k := newKiln(cx, opts)
	m := chatview.Bind(cx, kilnBackend{Host: h, k: k})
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
	return m, srv, k
}
