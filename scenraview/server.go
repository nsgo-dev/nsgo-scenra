package scenraview

import (
	"context"
	"encoding/json"
	"slices"
	"sync"
	"time"

	agentio "github.com/oneo-me/nsgo-agio/agent"
	"github.com/oneo-me/nsgo-agio/mcp"
)

// ServerName names the editor's MCP server to agents.
const ServerName = "scenra"

// ToolView is what the user sees of the open folder, ToolLayout where
// the elements of a file's designs or component lay out, and ToolImage a
// rendered PNG of a design, component, variant, or specific element layer.
const (
	ToolView   = "get_view"
	ToolLayout = "get_layout"
	ToolImage  = "get_image"
)

// callLimit is how long a call waits for the editor to lay designs out
// before it answers without them.
const callLimit = 10 * time.Second

// Server tells agents over MCP what the user sees of the folder open in
// an editor, as agents edit its files themselves but cannot see the
// editor.
// An app starts it before its window, to give the agents it runs, and
// attaches each editor it opens; a call names the editor by its ID, which
// a conversation's system prompt gives, so an app showing several, such
// as in tabs, never answers one agent of another's folder.
type Server struct {
	srv     *mcp.Server
	mu      sync.Mutex
	editors []*Editor
}

// tabProperty is the argument naming the editor a call is about.
var tabProperty = map[string]any{"type": "string",
	"description": "The ID of the Scenra tab this conversation is about, as your instructions give it"}

// Listen starts a server on the loopback interface.
func Listen() (*Server, error) {
	s := &Server{}
	srv, err := mcp.Listen(mcp.Options{Name: ServerName, Tools: []mcp.Tool{{Name: ToolView,
		Description: "Tell what the user sees in Scenra: the open folder, the design or flow open in it, the node or element selected, the notes on elements, and the problems of the folder's Scenra files: those that do not parse, the classes that draw nothing, and how their designs lay out wrong, such as text cut off, elements outside their design or of no size, and w-full filling nothing. Call it before changing the files and after writing them.",
		InputSchema: map[string]any{"type": "object", "required": []string{"tab"}, "properties": map[string]any{
			"tab": tabProperty,
			"notes": map[string]any{"type": "string", "enum": []string{NotesAll, NotesOpen, NotesNone},
				"description": "Which notes to list: all of the folder's (the default), open for those of the open file and the components it uses, or none once you have read them; the problems show in full either way"},
		}}}, {Name: ToolLayout,
		Description: "Lay out a Scenra file's designs, or its component, as the editor draws them, and tell where each element went: its path, kind, x and y from the design's top left corner, width and height, element by element, and for a use the component and variants it draws. Paths inside a component follow a colon, and those of a design an outlet shows a bar.",
		InputSchema: map[string]any{"type": "object", "required": []string{"tab", "path"}, "properties": map[string]any{
			"tab":     tabProperty,
			"path":    map[string]any{"type": "string", "description": "The file's path in the open folder, such as main.scenra or components/tab.scenra"},
			"design":  map[string]any{"type": "string", "description": "The ID of one design of a file of several; all of them when left out"},
			"variant": map[string]any{"type": "string", "description": "The ID of the component's variant to draw it as; the component itself when left out"},
			"element": map[string]any{"type": "string", "description": "The path of one element, as get_layout and get_view write it, such as 0.2.1 or 0.1.0:0.1, to tell only it and what it holds; every element when left out"},
			"depth":   map[string]any{"type": "integer", "minimum": 0, "description": "How many levels under the element, or the top, to list; deeper elements are counted, not listed. All of them when left out"},
		}}}, {Name: ToolImage,
		Description: "Render a Scenra design, component, variant, or specific element layer to a PNG image file and return its path and dimensions so you can read the PNG to inspect it visually.",
		InputSchema: map[string]any{"type": "object", "required": []string{"tab", "path"}, "properties": map[string]any{
			"tab":     tabProperty,
			"path":    map[string]any{"type": "string", "description": "The file's path in the open folder, such as main.scenra or components/tab.scenra"},
			"design":  map[string]any{"type": "string", "description": "The ID of one design of a file of several; required when the file has several designs"},
			"variant": map[string]any{"type": "string", "description": "The ID of the component's variant to draw it as; the component itself when left out"},
			"element": map[string]any{"type": "string", "description": "The path of one element (layer), as get_layout and get_view write it, such as 0.2.1 or 0.1.0:0.1, to render only that layer; the whole design or component when left out"},
		}}}},
		Call: s.call})
	if err != nil {
		return nil, err
	}
	s.srv = srv
	return s, nil
}

// Agent is how agents reach the server, for host.Options.
func (s *Server) Agent() agentio.MCPServer { return s.srv.Agent() }

// Attach answers the calls naming e's ID from now on, until e's scope
// ends.
func (s *Server) Attach(e *Editor) {
	s.mu.Lock()
	s.editors = append(s.editors, e)
	s.mu.Unlock()
	e.cx.Cleanup(func() {
		s.mu.Lock()
		s.editors = slices.DeleteFunc(s.editors, func(x *Editor) bool { return x == e })
		s.mu.Unlock()
	})
}

// editor is the editor attached with the ID tab, or why there is none.
func (s *Server) editor(tab string) (*Editor, string) {
	s.mu.Lock()
	editors := slices.Clone(s.editors)
	s.mu.Unlock()
	switch {
	case len(editors) == 0:
		return nil, "error: no Scenra editor is open"
	case tab == "":
		return nil, "error: give tab, the ID of the Scenra tab your instructions name"
	}
	for _, e := range editors {
		if e.ID() == tab {
			return e, ""
		}
	}
	return nil, "error: no Scenra tab " + tab + " is open; the user may have closed it"
}

// Close stops the server.
func (s *Server) Close() error { return s.srv.Close() }

// call answers a call on the UI's goroutine and waits for it.
func (s *Server) call(ctx context.Context, name string, arguments json.RawMessage) (string, bool) {
	var named struct{ Tab string }
	if len(arguments) > 0 {
		if err := json.Unmarshal(arguments, &named); err != nil {
			return "error: " + err.Error(), true
		}
	}
	e, missing := s.editor(named.Tab)
	if e == nil {
		return missing, true
	}
	type answer struct {
		text   string
		failed bool
	}
	done := make(chan answer, 2)
	switch name {
	case ToolLayout:
		var args struct {
			Path, Design, Variant, Element string
			Depth                          *int
		}
		if err := json.Unmarshal(arguments, &args); err != nil || args.Path == "" {
			return "error: " + ToolLayout + " takes the path of a file", true
		}
		depth := -1
		if args.Depth != nil {
			if *args.Depth < 0 {
				return "error: depth counts levels from 0", true
			}
			depth = *args.Depth
		}
		e.cx.Post(func() {
			e.layoutOf(args.Path, args.Design, args.Variant, args.Element, depth, func(text string, failed bool) { done <- answer{text, failed} })
		})
	case ToolImage:
		var args struct {
			Path, Design, Variant, Element string
		}
		if err := json.Unmarshal(arguments, &args); err != nil || args.Path == "" {
			return "error: " + ToolImage + " takes the path of a file", true
		}
		e.cx.Post(func() {
			e.imageOf(args.Path, args.Design, args.Variant, args.Element, func(text string, failed bool) { done <- answer{text, failed} })
		})
	default:
		var args struct{ Notes string }
		if len(arguments) > 0 {
			if err := json.Unmarshal(arguments, &args); err != nil {
				return "error: " + err.Error(), true
			}
		}
		switch args.Notes {
		case "":
			args.Notes = NotesAll
		case NotesAll, NotesOpen, NotesNone:
		default:
			return "error: notes takes " + NotesAll + ", " + NotesOpen + " or " + NotesNone, true
		}
		e.cx.Post(func() {
			// The view without the layout answers if laying out takes too
			// long.
			var timer *time.Timer
			e.viewLaidOut(args.Notes, func(quick string) {
				timer = time.AfterFunc(callLimit, func() { done <- answer{quick, false} })
			}, func(text string) {
				timer.Stop()
				done <- answer{text, false}
			})
		})
	}
	select {
	case a := <-done:
		return a.text, a.failed
	case <-ctx.Done():
		return "error: " + ctx.Err().Error(), true
	}
}
