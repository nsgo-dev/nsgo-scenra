package scenraview

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/oneo-me/nsgo-scenra/flowfile"
	"github.com/oneo-me/nsgo-scenra/scenraview/locales"
)

// pinSize is a comment pin's diameter on screen, and noteSize a note tag's.
const (
	pinSize  = 22
	noteSize = 14
)

// noteColor and noteInk are a sticky note's yellow and the mark on it.
var (
	noteColor = core.RGB(0xfacc15)
	noteInk   = core.RGB(0x713f12)
)

// remarkPins mark the elements of the designs of s the user commented on
// with a pin on each one's top right corner, and those noted with a small
// yellow tag left of a comment's pin that shows only while glow is up, so
// notes flash with the taps and stay out of the way; their size on screen
// is the same at any zoom.
func remarkPins(cx *core.Scope, s flowfile.File, sel selection, zoom func() float64, glow *core.AnimatedValue) []core.Node {
	colors := ui.ColorsOf(cx)
	commented := map[string]bool{}
	for _, c := range s.Comments() {
		commented[elementKey(c.Screen, c.Path)] = true
	}
	pin := func(path, testID string, size, iconSize core.Points, shift bool, icon func() *core.SVG, background, color func() core.Color, animated *core.AnimatedStyle) core.Node {
		return core.View{TestID: testID, PointerEvents: core.PointerEventsNone,
			StyleFunc: func() core.Style {
				sel.laidOut.Get()
				b, ok := sel.bounds(path)
				if !ok {
					return core.Style{Display: core.DisplayNone}
				}
				x := b.Origin.X + b.Size.Width - size/2
				if shift {
					x -= core.Points(float64(pinSize/2+size/2+4) / zoom())
				}
				return core.Style{Position: core.Absolute, Left: core.Pt(x), Top: core.Pt(b.Origin.Y - size/2),
					Width: core.Pt(size), Height: core.Pt(size), CornerRadius: size / 2, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
					Background: background(), Transform: core.Transform{Scale: float32(1 / zoom())}, Animated: animated}
			},
			Children: []core.Node{ui.Icon(icon, iconSize, color)}}
	}
	var out []core.Node
	for _, c := range s.Comments() {
		key := elementKey(c.Screen, c.Path)
		out = append(out, pin(key, "comment-pin-"+key, pinSize, 12, false, lucide.MessageSquare, colors.Accent, colors.OnAccent, nil))
	}
	for _, n := range s.Notes() {
		key := elementKey(n.Screen, n.Path)
		out = append(out, pin(key, "note-pin-"+key, noteSize, 9, commented[key], lucide.StickyNote,
			func() core.Color { return noteColor }, func() core.Color { return noteInk }, &core.AnimatedStyle{Opacity: glow}))
	}
	return out
}

// elementOf is the element of f's designs at key.
func elementOf(f flowfile.File, key string) (flowfile.Element, bool) {
	screen, path, ok := splitKey(key)
	if !ok || screen >= len(f.Screens) {
		return flowfile.Element{}, false
	}
	return flowfile.ElementAt(f.Screens[screen].UI, path)
}

// keyLabel names the element of f's designs at key as the agent and the
// inspector do: its path, after its design's ID in a file of several.
func keyLabel(f flowfile.File, key string) string {
	screen, path, ok := splitKey(key)
	if !ok || !f.Several() || screen >= len(f.Screens) {
		return path
	}
	return f.Screens[screen].ID + " " + path
}

// resolvePrompt asks the assistant to resolve the comment on the element
// of f's designs at key.
func resolvePrompt(tr locales.Messages, f flowfile.File, key, comment string) string {
	screen, path, _ := splitKey(key)
	if f.Several() && screen < len(f.Screens) {
		return tr.ResolveDesignComment(path, f.Screens[screen].ID, comment)
	}
	return tr.ResolveComment(path, comment)
}
