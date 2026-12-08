// Package scenraview gives NSGo apps support for Scenra files: an Editor
// of a folder of them that opens, edits, saves and undoes them, with an
// assistant that draws in the folder, and views of it that an app shows
// as Scenra's Window or lays out itself. The app supplies the agents and
// keeps its own menus, settings and window.
package scenraview

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

// The views show an Editor. An app composes them, or shows its Window;
// each follows the document the editor shows.

// Header names the document shown and switches between a design and its
// flow. As the window's TitleBar, it drags the window and keeps clear of
// the window controls.
type Header struct {
	Editor   *Editor
	TitleBar bool
}

// Render implements core.Node.
func (h Header) Render(cx *core.Scope) core.Node { return header(cx, h.Editor, h.TitleBar) }

// Sidebar is the open folder's Scenra files as a tree, which shows the
// one chosen and makes new ones.
type Sidebar struct{ Editor *Editor }

// Render implements core.Node.
func (s Sidebar) Render(cx *core.Scope) core.Node { return sidebar(cx, s.Editor, false) }

// Inspector is the layers of the open file over the properties of what
// is selected in it.
type Inspector struct{ Editor *Editor }

// Render implements core.Node.
func (i Inspector) Render(cx *core.Scope) core.Node { return inspector(cx, i.Editor, false) }

// Workspace is the file the Sidebar opened: a design, on which the user
// comments, or a flow chart; or, while none is, a way to open a folder or
// make a file.
type Workspace struct{ Editor *Editor }

// Render implements core.Node.
func (w Workspace) Render(cx *core.Scope) core.Node { return workspacePane(cx, w.Editor) }

// Assistant is the conversation about the open folder, which draws in
// it, over its composer. As the window's TitleBar, its header drags the
// window and keeps clear of the window controls.
type Assistant struct {
	Editor   *Editor
	TitleBar bool
}

// Render implements core.Node.
func (a Assistant) Render(cx *core.Scope) core.Node {
	return assistantPane(cx, a.Editor.a, a.TitleBar, false)
}

// Window is Scenra's layout: the Workspace filling it, under the Header
// over the Sidebar, which floats over the Workspace as a card, and the
// assistant's composer floating at the window's bottom center, which
// grows into one card with the conversation while the assistant has the
// focus. The canvases
// draw under them but center clear of them. With TitleBar, its top is
// the window's title bar. NoHeader leaves the Header out, for an app
// naming the document elsewhere, such as in its tabs. While the editor's
// PanelsHidden, the Header and Workspace fill it; the panels stay
// mounted, keeping the tree's and the conversation's state.
type Window struct {
	Editor   *Editor
	TitleBar bool
	NoHeader bool
}

// floatGap is how far a floating panel keeps from the window's edges and
// the workspace; composerBottom keeps the floating composer clear of the
// bottom edge.
const (
	floatGap       core.Points = 8
	composerBottom core.Points = 24
)

// canvasToolbar centers a floating strip of tools at the top of a canvas
// without taking pointer events beside it.
func canvasToolbar(cx *core.Scope, tools ...core.Node) core.Node {
	colors := ui.ColorsOf(cx)
	fin := ui.FinOf(cx)
	return core.View{
		Style: core.Style{
			Position: core.Absolute, Top: core.Pt(floatGap), Left: core.Pt(0), Right: core.Pt(0),
			AlignItems: core.AlignCenter, PointerEvents: core.PointerEventsBoxNone,
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{
					Direction: core.Row, Gap: 2, Padding: core.All(4),
					CornerRadius: ui.RadiusControl + 4, BorderWidth: 1,
				},
				StyleFunc: func() core.Style {
					return fin.Raised().Over(core.Style{Background: colors.Surface(), BorderColor: colors.Border()})
				},
				Children: tools,
			},
		},
	}
}

// Render implements core.Node.
func (w Window) Render(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)
	e := w.Editor
	shown := func() bool { return !e.PanelsHidden() }
	docked := func() bool { return shown() && e.a.m != nil && e.folder.Get() != "" }
	// What the panels and the Header cover of the Workspace, which its
	// canvases lay out clear of.
	header := core.NewSignal(cx, core.Points(0))
	cx.Effect(func() {
		in := core.Edges{Top: header.Get()}
		if shown() {
			in.Left = floatGap + e.sidebarWidth.Get()
			in.Right = floatGap + e.inspectorWidth.Get()
		}
		core.Untracked(cx, func() bool { e.insets.Set(in); return true })
	})
	cx.Cleanup(func() { e.insets.Set(core.Edges{}) })
	fill := core.Style{Position: core.Absolute, Left: core.Pt(0), Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0)}
	// The panels' layer lets the pointer through to the Workspace but
	// where a panel is.
	through := core.Style{PointerEvents: core.PointerEventsBoxNone}
	// A press elsewhere leaves the assistant, as the platform keeps the
	// focus in its composer.
	leave := func(core.MouseButtonEvent) { e.a.collapse() }
	return core.View{Style: ui.FillRest, StyleFunc: ui.Filled(colors.Inset), Children: []core.Node{
		core.View{TestID: "workspace", Style: fill, OnMouseDown: leave, Children: []core.Node{Workspace{e}}},
		core.View{Style: fill.Merge(through), Children: []core.Node{
			core.Show{When: func() bool { return !w.NoHeader }, Then: func(*core.Scope) core.Node {
				return core.View{OnLayout: func(b core.Bounds) { header.Set(b.Size.Height) }, OnMouseDown: leave,
					Children: []core.Node{Header{Editor: e, TitleBar: w.TitleBar}}}
			}},
			core.View{Style: ui.FillRest.Merge(through).Merge(core.Style{Direction: core.Row}), Children: []core.Node{
				core.View{OnMouseDown: leave, StyleFunc: func() core.Style {
					if shown() {
						return core.Style{Direction: core.Row, FlexShrink: core.Shrink(0), Padding: core.Edges{Left: floatGap, Top: floatGap, Bottom: floatGap}}
					}
					return core.Style{Display: core.DisplayNone}
				}, Children: []core.Node{floatingCard(cx, colors.Surface, sidebar(cx, e, true))}},
				core.View{Style: ui.FillRest.Merge(through)},
				core.View{OnMouseDown: leave, StyleFunc: func() core.Style {
					if shown() {
						return core.Style{Direction: core.Row, FlexShrink: core.Shrink(0), Padding: core.Edges{Right: floatGap, Top: floatGap, Bottom: floatGap}}
					}
					return core.Style{Display: core.DisplayNone}
				}, Children: []core.Node{floatingCard(cx, colors.Surface, inspector(cx, e, true))}},
			}},
		}},
		// The assistant centers in the window, as far from its sides as
		// the sidebar keeps from the left.
		core.View{Style: through, StyleFunc: func() core.Style {
			if !docked() {
				return core.Style{Display: core.DisplayNone}
			}
			return core.Style{Position: core.Absolute, Left: core.Pt(0), Top: core.Pt(header.Get()), Right: core.Pt(0), Bottom: core.Pt(0),
				AlignItems: core.AlignCenter, JustifyContent: core.JustifyEnd, Padding: core.Edges{Top: floatGap, Right: 2*floatGap + e.inspectorWidth.Get(), Bottom: composerBottom, Left: 2*floatGap + e.sidebarWidth.Get()}}
		}, Children: []core.Node{assistantPane(cx, e.a, false, true)}},
	}}
}

// panelResizeHandle sits along a panel's edge to drag-resize its dimension and
// double-click to restore the default size.
func panelResizeHandle(cx *core.Scope, axis base.Axis, edge base.HandleEdge, delta core.Points, label, testID string, size func() core.Points, set func(core.Points, bool), resetSize core.Points) core.Node {
	colors := ui.ColorsOf(cx)
	state := core.NewSignal(cx, base.HandleIdle)
	var start core.Points
	lineStyle := core.Style{Width: core.Pt(2)}
	if axis == base.Vertical {
		lineStyle = core.Style{Height: core.Pt(2)}
	}
	return base.ResizeHandle{
		Axis:          axis,
		Edge:          edge,
		Thickness:     6,
		Label:         label,
		TestID:        testID,
		OnStateChange: state.Set,
		OnDragStart:   func() { start = size() },
		OnDragMove:    func(offset core.Points) { set(start+delta*offset, false) },
		OnDragEnd:     func(offset core.Points) { set(start+delta*offset, true) },
		OnDoublePress: func() { set(resetSize, true) },
		Style:         lineStyle,
		StyleFunc: func() core.Style {
			switch state.Get() {
			case base.HandleHovered, base.HandlePressed:
				return core.Style{Background: ui.Alpha(colors.Accent(), 0.45)}
			case base.HandleDragging:
				return core.Style{Background: colors.Accent()}
			default:
				return core.Style{Background: core.Transparent}
			}
		},
	}
}

// floatingCard is a panel floating over the workspace: rounded, edged and
// shadowed, on fill. The shadow is the card's and the clip its content's,
// so the shadow falls outside.
func floatingCard(cx *core.Scope, fill func() core.Color, panel core.Node) core.Node {
	colors := ui.ColorsOf(cx)
	return core.View{Style: ui.FillRest.Merge(core.Style{CornerRadius: ui.RadiusCard, OutlineWidth: 1}),
		StyleFunc: func() core.Style {
			return core.Style{Background: fill(), OutlineColor: colors.Line(), Shadows: []core.BoxShadow{
				ui.Shadow(0, 1, 2, 0, ui.Black(0.05)),
				ui.Shadow(0, 4, 16, 0, ui.Black(0.08)),
			}}
		},
		Children: []core.Node{core.View{Style: ui.FillRest.Merge(core.Style{CornerRadius: ui.RadiusCard, Overflow: core.Hidden}), Children: []core.Node{panel}}},
	}
}
