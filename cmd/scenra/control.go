package main

import (
	"encoding/json"
	"os"
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/oneo-me/nsgo-agio/mcp"

	"github.com/oneo-me/nsgo-scenra/cmd/scenra/cli"
	"github.com/oneo-me/nsgo-scenra/scenraview"
)

// startControl lets the command line act on the window for as long as cx lasts: srv's Control serves the editors' tools and the app's own, and a session file only the user reads tells the command line how to reach it. Agents never get it, though the user's commands they run may use it, as they may write the files anyway.
func startControl(cx *core.Scope, srv *scenraview.Server, t *tabs) {
	c, err := srv.Control(cx, scenraview.ControlOptions{
		Tools: []mcp.Tool{{Name: cli.ToolTabs, Description: "List the open tabs as JSON: each one's ID, folder, file shown, and whether it shows, has unsaved changes and has an agent at work.",
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{}}}},
		Handle: func(name string, _ json.RawMessage, done func(string, bool)) {
			switch name {
			case cli.ToolTabs:
				done(t.list(), false)
			default:
				done("error: no tool "+name, true)
			}
		},
		Shown: func() *scenraview.Editor { return core.Untracked(cx, t.editorShown) },
	})
	if err != nil {
		return
	}
	m := c.Endpoint()
	remove, err := cli.Publish(cli.Session{PID: os.Getpid(), URL: m.URL, Token: strings.TrimPrefix(m.Headers["Authorization"], "Bearer "),
		Development: core.App().Development})
	if err != nil {
		return
	}
	cx.Cleanup(remove)
}

// list is the open tabs, in order, as JSON of []cli.Tab.
func (t *tabs) list() string {
	shown := t.shown.GetUntracked()
	out := []cli.Tab{}
	for _, tb := range t.open.GetUntracked() {
		core.Untracked(t.cx, func() bool {
			out = append(out, cli.Tab{ID: tb.e.ID(), Folder: tb.folder, File: tb.e.Path(), Shown: tb == shown, Unsaved: tb.e.Edited(), Working: tb.e.AgentsWorking()})
			return true
		})
	}
	data, _ := json.Marshal(out)
	return string(data)
}
