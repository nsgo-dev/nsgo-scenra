package scenraview

import (
	"context"
	"encoding/json"
	"maps"
	"path/filepath"
	"slices"
	"sync"

	"github.com/nsgo-dev/nsgo/core"
	agentio "github.com/oneo-me/nsgo-agio/agent"
	"github.com/oneo-me/nsgo-agio/mcp"
)

// Control is a second MCP server on the loopback interface, for a host's own clients rather than its agents, such as a command line acting on the window: it answers the agents' tools about any editor attached to its Server, and the host's own tools. Agents never get its address or token, so tools a host adds that change what the user sees stay out of their reach.
//
// A call names its editor by tab, else by folder, the folder an editor has open, else by an absolute path, the file a tool takes, in an editor's folder, else by cwd, a working directory in an editor's folder, else it is about the editor the host shows. Paths compare with their links resolved, and the deepest folder holding a path wins.
type Control struct {
	s   *Server
	srv *mcp.Server
	cx  *core.Scope
	o   ControlOptions
	// gone closes as cx ends, so a host's tool it was to answer ends then.
	gone chan struct{}
}

// ControlOptions configure a Control.
type ControlOptions struct {
	// Tools are the host's own tools, which Handle answers on the UI goroutine of the scope the Control runs in, calling done once.
	Tools  []mcp.Tool
	Handle func(name string, arguments json.RawMessage, done func(text string, failed bool))
	// Shown is the editor the host shows, nil for none, which calls naming no editor otherwise are about. It runs on the UI goroutine.
	Shown func() *Editor
}

// ControlName names the Control's server.
const ControlName = ServerName + "-control"

// Control starts a Control serving the editors attached to s, until cx ends.
func (s *Server) Control(cx *core.Scope, o ControlOptions) (*Control, error) {
	c := &Control{s: s, cx: cx, o: o, gone: make(chan struct{})}
	srv, err := mcp.Listen(mcp.Options{Name: ControlName, Tools: append(controlTools(), o.Tools...), Call: c.call})
	if err != nil {
		return nil, err
	}
	c.srv = srv
	var once sync.Once
	cx.Cleanup(func() { once.Do(func() { srv.Close(); close(c.gone) }) })
	return c, nil
}

// Endpoint is how a client reaches the Control: its URL and the header carrying its token.
func (c *Control) Endpoint() agentio.MCPServer { return c.srv.Agent() }

// controlTools are the agents' tools, which may name their editor in the other ways Control takes.
func controlTools() []mcp.Tool {
	var out []mcp.Tool
	for _, t := range tools() {
		schema := maps.Clone(t.InputSchema)
		props := maps.Clone(schema["properties"].(map[string]any))
		props["tab"] = map[string]any{"type": "string", "description": "The ID of the Scenra tab the call is about"}
		props["folder"] = map[string]any{"type": "string", "description": "The absolute path of the folder open in the tab the call is about"}
		props["cwd"] = map[string]any{"type": "string", "description": "An absolute working directory; the call is about the tab whose folder holds it, when no other names one"}
		if p, ok := props["path"].(map[string]any); ok {
			p = maps.Clone(p)
			p["description"] = p["description"].(string) + ", or its absolute path, which names the tab holding it unless tab or folder does"
			props["path"] = p
		}
		schema["properties"] = props
		schema["required"] = slices.DeleteFunc(slices.Clone(schema["required"].([]string)), func(s string) bool { return s == "tab" })
		t.InputSchema = schema
		out = append(out, t)
	}
	return out
}

// call answers a client's call.
func (c *Control) call(ctx context.Context, name string, arguments json.RawMessage) (string, bool) {
	switch name {
	case ToolView, ToolLayout, ToolImage:
	default:
		return c.host(ctx, name, arguments)
	}
	var named struct{ Tab, Folder, Path, Cwd string }
	if err := json.Unmarshal(arguments, &named); err != nil {
		return "error: " + err.Error(), true
	}
	a, missing := c.editor(ctx, named.Tab, named.Folder, named.Path, named.Cwd)
	if a.e == nil {
		return missing, true
	}
	return answer(ctx, a, name, arguments)
}

// host answers a call of the host's tool name on the UI's goroutine.
func (c *Control) host(ctx context.Context, name string, arguments json.RawMessage) (string, bool) {
	if c.o.Handle == nil {
		return "error: no tool " + name, true
	}
	type reply struct {
		text   string
		failed bool
	}
	done := make(chan reply, 1)
	c.cx.Post(func() {
		var once sync.Once
		c.o.Handle(name, arguments, func(text string, failed bool) { once.Do(func() { done <- reply{text, failed} }) })
	})
	select {
	case r := <-done:
		return r.text, r.failed
	case <-c.gone:
		return "error: Scenra closed before it answered", true
	case <-ctx.Done():
		return "error: " + ctx.Err().Error(), true
	}
}

// editor is the editor a call names, in the order Control tells, or why there is none.
func (c *Control) editor(ctx context.Context, tab, folder, path, cwd string) (attached, string) {
	editors := c.s.attachedNow()
	if len(editors) == 0 {
		return attached{}, "error: no folder is open in Scenra"
	}
	switch {
	case tab != "":
		for _, a := range editors {
			if a.e.ID() == tab {
				return a, ""
			}
		}
		return attached{}, "error: no Scenra tab " + tab + " is open"
	case folder != "":
		folder = realPath(folder)
		for _, a := range editors {
			if dir := a.e.folderNow(); dir != "" && realPath(dir) == folder {
				return a, ""
			}
		}
		return attached{}, "error: no Scenra tab has " + folder + " open"
	}
	if path != "" && filepath.IsAbs(path) {
		if a, ok := editorHolding(editors, path); ok {
			return a, ""
		}
		return attached{}, "error: no Scenra tab has a folder holding " + path + " open"
	}
	if cwd != "" {
		if a, ok := editorHolding(editors, cwd); ok {
			return a, ""
		}
	}
	shown := make(chan *Editor, 1)
	c.cx.Post(func() {
		var e *Editor
		if c.o.Shown != nil {
			e = c.o.Shown()
		}
		shown <- e
	})
	var e *Editor
	select {
	case e = <-shown:
	case <-c.gone:
		return attached{}, "error: Scenra closed before it answered"
	case <-ctx.Done():
		return attached{}, "error: " + ctx.Err().Error()
	}
	for _, a := range c.s.attachedNow() {
		if e != nil && a.e == e {
			return a, ""
		}
	}
	return attached{}, "error: Scenra shows no folder; name one with tab or folder, or call from a working directory in one"
}

// editorHolding is the editor among editors whose open folder holds path most closely.
func editorHolding(editors []attached, path string) (attached, bool) {
	path = realPath(path)
	var best attached
	depth := -1
	for _, a := range editors {
		dir := a.e.folderNow()
		if dir == "" {
			continue
		}
		dir = realPath(dir)
		if within(dir, path) && len(dir) > depth {
			best, depth = a, len(dir)
		}
	}
	return best, depth >= 0
}
