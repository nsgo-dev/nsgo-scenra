// Package flowfile reads and writes Scenra files: plain text documents
// that each hold designs of an app's screens, one component designs
// share or flow charts, line by line. A folder of them is a project,
// which keeps its designs at its top, its flows in flows/ and its
// components in components/, without folders of their own.
//
//	# A comment runs to the end of the line; indentation is free.
//	design sign-in name="Sign in" device=phone gap=120  # or tablet, desktop; width=, height= resize it
//	box class="flex-1 gap-4 p-6"
//	  text "Welcome back" class="text-2xl font-bold"
//	  box class="flex-row items-center gap-2 rounded-xl border border-border px-3 h-11"
//	    icon mail class="size-4 text-muted-foreground"
//	    text "you@example.com" class="text-muted-foreground"
//	  end
//	  box class="h-11 items-center justify-center rounded-xl bg-blue-600" tap="open home"
//	    text "Sign in" class="font-semibold text-white"
//	  end
//	  box class="rounded-full bg-white/60 backdrop-blur-lg px-4 py-2" glass=regular
//	    text "Floating"
//	  end
//	  box class="size-16 rounded-full overflow-hidden bg-red-600" mask="bottom 65%"   # or top/left/right, sweep-cw/sweep-ccw
//	  end
//	  box class="flex-row gap-2"
//	    box class="group selected:bg-blue-50" tap="tab mail"   # selected while mail shows
//	      text "Mail" class="group-selected:text-blue-600"
//	    end
//	    box tap="tab phone" note="Sends a code by SMS"
//	      text "Phone"
//	    end
//	  end
//	  box panel=mail                   # the first panel of its siblings shows
//	    text "We mail you a link"
//	  end
//	  box panel=phone
//	    text "We text you a code"
//	  end
//	  text "No account?" tap="open #sign-up"   # a design of this file
//	  text key=signIn                  # its message in locales/en.yaml, zh-Hans.yaml…
//	  image "A cup of coffee" class="h-40 rounded-2xl"
//	  image "Latte art" src="assets/latte.jpg" class="h-40"   # or a URL; rendering=pixelated, slice=, slice-scale=, repeat=, tile-scale=
//	  video "The cup turning" src="assets/cup.mp4" poster="assets/cup.png" class="h-40"   # or .mov, .m4v
//	  model "The cup" src="assets/models/cup/cup.assembly.yaml" camera="35 20" spin=30 class="h-40"   # or .cad.yaml, .sculpt.yaml, .scene.yaml, .glb
//	  svg "<svg viewBox='0 0 100 40'><path d='M0 30 L50 10 L100 20' stroke='#2563eb' fill='none'/></svg>"
//	  box class="flex-1" outlet=content   # designs of other files fill it
//	    text "Pick a tab"
//	  end
//	  use tab-bar class="mt-auto"      # components/tab-bar.scenra
//	end
//
//	design sign-up name="Sign up"      # another design of the file
//	text "Back" tap=close
//	icon x tap="close window"          # closes the window it shows in; see Tap
//
//	design in="main#content"         # fills main.scenra's outlet content
//	design mode="tea compact"        # modes of variables.yaml; see VariablesFile
//	design class="bg-zinc-50 rounded-none border-0"   # its frame's look
//	design key=orderDetail           # named by a message of locales/, such as "Orders/Detail"
//
//	component width=fill preview=360 backdrop="bg-muted > bg-black/5"   # in components/tab-bar.scenra
//	box class="group flex-row border-t border-border px-2 pt-2 pb-7 selected:bg-muted"
//	  icon house class="size-6" name=home   # a use changes it by name
//	end
//	variant store home=store         # a state drawn beside it, uses pick
//	variant chosen variant=store state=selected
//
//	use tab-bar variant=chosen home.class="text-amber-600"   # see Instance
//
//	component                        # in components/card.scenra
//	box class="gap-2 p-4"
//	  slot header                    # a use's fill header draws here
//	    text "Title"                 # unless it fills nothing
//	  end
//	  slot                           # the default slot
//	  end
//	end
//
//	use card                         # fills end before the use's end
//	  fill header
//	    text "Your order"
//	  end
//	  fill
//	    use menu-item
//	  end
//	end
//
//	flow sign-in name="Sign in" direction=right   # or down
//	node start "Tap Sign in" kind=start
//	node check "Check password" kind=decision note="Lock after 5 tries"
//	node home "Show home" kind=end status=done
//	start -> check
//	check -> home "valid"
//	check ..> start "invalid"        # a dashed edge
//	a -> b -> c                      # a chain of edges
//
//	flow reset name="Reset password"   # another flow of the file
//	node ask "Ask for the email"
//
// A file's first line says what it holds, designs, a component or flows,
// never two kinds. Each design or flow starts with its line, which may
// give it an ID, needed once a file holds several, and a name the editor
// shows; the first's names the file, in the group before its /, such
// as name="Orders/Detail", which the editor lists it under, as groups do
// not nest. Its key= names a message of the catalogs holding the name in
// each language, which shows in place of name=, as a text's key does.
// The first line may set the gap in points the editor lays the file's
// designs or flows out apart. A file holds one component. A design is one
// element a line, and a box holds the lines up to its end. The interface is a few
// primitives, listed in Elements, each shaped by Tailwind CSS classes, so
// a design can look like anything rather than like the controls of one
// toolkit. A design is drawn at its device's size unless its line
// sets width or height in points. A component is drawn bare, as large as
// it needs unless it sets a width, or width=fill for one filling the
// width where it is used, which shows at its preview width or else its
// device's, or a height, on the layers of classes of its backdrop,
// beside the variants its file declares, states uses pick by ID. Those
// sizes are its drawing's alone: its uses take the sizes their classes
// give. It lives in the components folder
// at the top of the project, so any design or component uses it by its
// path there; any design, at the top or a view, draws as a component
// too, its first design, by its name, which a component's wins over. A
// use is one element, drawn as the component's element at
// its top, which takes the use's classes, or else a box holding the
// component's elements, and may change the texts, classes, pictures and
// taps of the elements the component names, as Figma's instances and
// Sketch's symbols do, and fill the component's slots with elements of
// its own, which it holds in fills up to its end.
// An image shows a picture of the assets folder at the top of the
// project, named by its path there, or one at a URL, and else a
// placeholder its text describes; rendering=pixelated scales it with
// nearest-neighbor sampling for pixel art, slice= (1, 2 or 4 pixel
// insets) with optional slice-scale= stretches it as a 9-slice image,
// and repeat= (both, x or y) with optional tile-scale= tiles it across
// its bounds. Standard object-cover, object-contain, object-fill,
// object-none, object-scale-down and object-* positioning classes fit
// non-tiled images inside their box.
// A video plays a clip of the assets folder, muted and repeating, fitted as an image is, and else a placeholder its text describes; drawings that do not play, such as previews and rendered pictures, show its poster= picture, named as an image's src is, in its place.
// A model draws a 3D object of the assets folder from its source or a built file, whole and over what is behind it, and else a placeholder its text describes. camera= is where it is seen from, the degrees around it, 0 in front and 90 at its right, and above it, and spin= the degrees a second it turns in the editor; drawings that do not play show it at rest there.
// Both box and image take mask= for linear progress clipping (bottom,
// top, left or right by percentage) and radial clock-sweep overlays
// (sweep-cw or sweep-ccw by percentage or degrees, with optional from
// <angle>deg, or none).
// A text's key names its message in the catalogs of the locales folder
// at the top of the project, a file per language named as NSGo's are;
// see LocalesDir. The colors, lengths and words designs share are
// variables of the project's variables file, which classes name as a
// theme's roles and tokens, such as bg-brand and p-(--gutter), and whose
// values change by modes, as Figma's, which mode= shows on a design, an
// element, a use or a variant; see VariablesFile.
// Any element may carry a note, which says what the design cannot show,
// such as when it changes. The editor plays a design: pressing an element with a tap opens another
// design, of its file or another, closes the one shown, returning to the
// one that opened it, or shows the panels of a name in place of their
// siblings. A design may fill a box of another that marks itself an
// outlet, as a window's content area, which it plays in, so the rest of
// the window stays; see Host. The element whose tap opens the design holding it or shows
// the tab shown is selected, which selected: and group-selected: classes
// style. An edge may name nodes no line of its flow declares; they take
// their ID as their label.
//
// Format writes a file back in the canonical form, without the #
// comments.
package flowfile

import (
	"fmt"
	"slices"
	"strings"
)

// Direction is the way edges point.
type Direction string

const (
	Down  Direction = "down"
	Right Direction = "right"
)

// Kinds a node may be; an empty kind is a task.
var Kinds = []string{"task", "start", "end", "decision", "data", "note"}

// Statuses a node may have; an empty status is none, and skipped fades it.
var Statuses = []string{"todo", "doing", "done", "blocked", "skipped"}

// Node is one box of the chart.
type Node struct {
	ID     string `json:"id"`
	Label  string `json:"label"`
	Note   string `json:"note,omitempty"`
	Kind   string `json:"kind,omitempty"`
	Status string `json:"status,omitempty"`
}

// Edge points from one node to another.
type Edge struct {
	From   string `json:"from"`
	To     string `json:"to"`
	Label  string `json:"label,omitempty"`
	Dashed bool   `json:"dashed,omitempty"`
}

// Flow is a flow chart of a file: the ID the editor names it by, needed
// once a file holds several, the name it shows it by, or the message Key
// names in the language shown, its direction,
// nodes and edges. Node IDs are unique in their flow.
type Flow struct {
	ID, Name  string
	Key       string
	Direction Direction
	Nodes     []Node
	Edges     []Edge
}

// Error is a line Parse could not read.
type Error struct {
	Line int
	Msg  string
}

func (e *Error) Error() string { return fmt.Sprintf("line %d: %s", e.Line, e.Msg) }

// ValidID reports whether id can name a node: letters, digits, _, - and .
func ValidID(id string) bool {
	if id == "" {
		return false
	}
	for _, r := range id {
		if !(r == '_' || r == '-' || r == '.' || r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r > 0x7f) {
			return false
		}
	}
	return true
}

// eachLine runs fn on the words of each line of src that has some, and
// stops at the first that fn says is wrong.
func eachLine(src string, fn func(toks []token) string) error {
	for i, line := range strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n") {
		toks, err := tokenize(line)
		if err != nil {
			return &Error{i + 1, err.Error()}
		}
		if len(toks) == 0 {
			continue
		}
		if msg := fn(toks); msg != "" {
			return &Error{i + 1, msg}
		}
	}
	return nil
}

// line reads a node or edges into d, and returns what is wrong with it.
func (d *Flow) line(toks []token) string {
	head := toks[0]
	switch {
	case !head.quoted && head.text == "node":
		if len(toks) < 2 || toks[1].quoted || !ValidID(toks[1].text) {
			return "node needs an ID of letters, digits, _, - or ."
		}
		node := Node{ID: toks[1].text}
		for _, t := range toks[2:] {
			key, value, ok := t.attr()
			switch {
			case !ok && node.Label == "":
				node.Label = t.text
			case !ok:
				return fmt.Sprintf("unexpected %q; write attributes as key=value", t.text)
			case key == "label":
				node.Label = value
			case key == "note":
				node.Note = value
			case key == "kind":
				if !slices.Contains(Kinds, value) {
					return fmt.Sprintf("unknown kind %q; use one of %s", value, strings.Join(Kinds, ", "))
				}
				node.Kind = value
			case key == "status":
				if value != "" && !slices.Contains(Statuses, value) {
					return fmt.Sprintf("unknown status %q; use one of %s", value, strings.Join(Statuses, ", "))
				}
				node.Status = value
			default:
				return fmt.Sprintf("unknown attribute %q", key)
			}
		}
		if i := d.node(node.ID); i >= 0 {
			// A declaration after an edge named the node fills it in.
			d.Nodes[i] = node
		} else {
			d.Nodes = append(d.Nodes, node)
		}
	default:
		return d.parseEdges(toks)
	}
	return ""
}

// fillLabels gives nodes without a label their ID.
func (d *Flow) fillLabels() {
	for i := range d.Nodes {
		if d.Nodes[i].Label == "" {
			d.Nodes[i].Label = d.Nodes[i].ID
		}
	}
}

// parseEdges reads a chain of edges, a -> b ..> c "label", and returns
// what is wrong with it.
func (d *Flow) parseEdges(toks []token) string {
	label := ""
	if last := toks[len(toks)-1]; last.quoted && len(toks) > 3 {
		label, toks = last.text, toks[:len(toks)-1]
	}
	if len(toks) < 3 || len(toks)%2 == 0 {
		return fmt.Sprintf("unexpected %q; a line of a flow is a node or edges such as a -> b", toks[0].text)
	}
	for i := 0; i+2 < len(toks); i += 2 {
		from, arrow, to := toks[i], toks[i+1], toks[i+2]
		if arrow.quoted || arrow.text != "->" && arrow.text != "..>" {
			return fmt.Sprintf("expected -> or ..> after %q", from.text)
		}
		for _, t := range []token{from, to} {
			if t.quoted || !ValidID(t.text) {
				return fmt.Sprintf("%q is not a node ID", t.text)
			}
			if d.node(t.text) < 0 {
				d.Nodes = append(d.Nodes, Node{ID: t.text})
			}
		}
		e := Edge{From: from.text, To: to.text, Dashed: arrow.text == "..>"}
		if i+3 == len(toks) {
			e.Label = label
		}
		d.Edges = append(d.Edges, e)
	}
	return ""
}

func (d *Flow) node(id string) int {
	return slices.IndexFunc(d.Nodes, func(n Node) bool { return n.ID == id })
}

// Node returns the node with id.
func (d Flow) Node(id string) (Node, bool) {
	if i := d.node(id); i >= 0 {
		return d.Nodes[i], true
	}
	return Node{}, false
}

// Clone returns a copy of d that shares nothing with it.
func (d Flow) Clone() Flow {
	d.Nodes, d.Edges = slices.Clone(d.Nodes), slices.Clone(d.Edges)
	return d
}

// body writes d's nodes and edges.
func (d Flow) body(b *strings.Builder) {
	if len(d.Nodes) > 0 {
		b.WriteByte('\n')
	}
	for _, n := range d.Nodes {
		fmt.Fprintf(b, "node %s %s", n.ID, quote(n.Label))
		if n.Kind != "" && n.Kind != "task" {
			fmt.Fprintf(b, " kind=%s", n.Kind)
		}
		if n.Status != "" {
			fmt.Fprintf(b, " status=%s", n.Status)
		}
		if n.Note != "" {
			fmt.Fprintf(b, " note=%s", quote(n.Note))
		}
		b.WriteByte('\n')
	}
	if len(d.Edges) > 0 {
		b.WriteByte('\n')
	}
	for _, e := range d.Edges {
		arrow := "->"
		if e.Dashed {
			arrow = "..>"
		}
		fmt.Fprintf(b, "%s %s %s", e.From, arrow, e.To)
		if e.Label != "" {
			fmt.Fprintf(b, " %s", quote(e.Label))
		}
		b.WriteByte('\n')
	}
}

// quote writes s as a quoted string.
func quote(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`, "\t", `\t`)
	return `"` + r.Replace(s) + `"`
}

// token is a word of a line: quoted when it was a quoted string as a
// whole, raw holding a key=value attribute's parts as written.
type token struct {
	text   string
	quoted bool
	// eq is where an unquoted = split the token, -1 when none did.
	eq int
}

// attr splits an attribute token into its key and value.
func (t token) attr() (key, value string, ok bool) {
	if t.quoted || t.eq < 0 {
		return "", "", false
	}
	return t.text[:t.eq], t.text[t.eq+1:], true
}

// tokenize splits a line into words and quoted strings, dropping a
// comment.
func tokenize(line string) ([]token, error) {
	var toks []token
	rs := []rune(line)
	for i := 0; i < len(rs); {
		if rs[i] == ' ' || rs[i] == '\t' {
			i++
			continue
		}
		if rs[i] == '#' {
			break
		}
		var b strings.Builder
		t := token{eq: -1}
		whole := rs[i] == '"'
		for i < len(rs) && rs[i] != ' ' && rs[i] != '\t' {
			switch c := rs[i]; {
			case c == '"':
				i++
				closed := false
				for i < len(rs) {
					c := rs[i]
					i++
					if c == '"' {
						closed = true
						break
					}
					if c == '\\' && i < len(rs) {
						e := rs[i]
						i++
						switch e {
						case 'n':
							b.WriteRune('\n')
						case 't':
							b.WriteRune('\t')
						default:
							b.WriteRune(e)
						}
						continue
					}
					b.WriteRune(c)
				}
				if !closed {
					return nil, fmt.Errorf("unclosed quote")
				}
			case c == '=' && t.eq < 0 && !whole:
				t.eq = b.Len()
				b.WriteRune(c)
				i++
			default:
				b.WriteRune(c)
				i++
			}
		}
		t.text, t.quoted = b.String(), whole
		toks = append(toks, t)
	}
	return toks, nil
}
