package scenraview

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/i18n"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/oneo-me/nsgo-scenra/flowfile"
	"github.com/oneo-me/nsgo-scenra/scenraview/locales"
)

const (
	inspectorWidth             = 280
	layersHeight   core.Points = 260

	layerScreenPrefix = "screen:"
	layerFlowPrefix   = "flow:"
)

func screenLayerKey(i int) string { return layerScreenPrefix + strconv.Itoa(i) }
func flowLayerKey(i int) string   { return layerFlowPrefix + strconv.Itoa(i) }

func parseScreenLayer(key string) (int, bool) {
	s, ok := strings.CutPrefix(key, layerScreenPrefix)
	if !ok {
		return 0, false
	}
	n, err := strconv.Atoi(s)
	return n, err == nil && n >= 0
}

func parseFlowLayer(key string) (int, bool) {
	s, ok := strings.CutPrefix(key, layerFlowPrefix)
	if !ok {
		return 0, false
	}
	n, err := strconv.Atoi(s)
	return n, err == nil && n >= 0
}

// inspector is the right sidebar: the layers of the open file on top,
// over the properties of what is selected in it.
func inspector(cx *core.Scope, e *Editor, floating bool) core.Node {
	tr := locales.For(cx)
	colors := ui.ColorsOf(cx)
	treeSel := ui.NewSelection(cx, false)
	// containerSel keeps a screen or flow root selected in the tree,
	// which the document's element and node selections do not hold.
	containerSel := core.NewSignal(cx, "")
	collapsed := core.NewSignalFunc(cx, map[string]bool(nil), maps.Equal[map[string]bool])
	shown := core.NewMemo(cx, e.cur)

	hasDoc := func() bool {
		return !e.empty() && e.page.Get() == "" && !e.cur().unread()
	}

	// Switching documents clears local tree state and resets expansion.
	cx.Effect(func() {
		shown.Get()
		core.Untracked(cx, func() bool {
			containerSel.Set("")
			collapsed.Set(nil)
			return true
		})
	})

	// Reveal expands every ancestor of key so it is visible in the tree.
	reveal := func(key string) {
		cur := collapsed.GetUntracked()
		if len(cur) == 0 {
			return
		}
		var next map[string]bool
		clear := func(k string) {
			if cur[k] {
				if next == nil {
					next = maps.Clone(cur)
				}
				delete(next, k)
			}
		}
		if screen, path, ok := splitKey(key); ok {
			clear(screenLayerKey(screen))
			if at, err := flowfile.ParsePath(path); err == nil {
				for i := 1; i < len(at); i++ {
					clear(elementKey(screen, flowfile.FormatPath(at[:i])))
				}
			}
		} else if flow, _, ok := splitNode(key); ok {
			clear(flowLayerKey(flow))
		}
		if next != nil {
			collapsed.Set(next)
		}
	}

	// Follow the canvas selection in the layers tree.
	cx.Effect(func() {
		if !hasDoc() {
			core.Untracked(cx, func() bool {
				containerSel.Set("")
				if treeSel.Len() > 0 {
					treeSel.Clear()
				}
				return true
			})
			return
		}
		d := e.cur()
		f := d.doc.Get()
		var key string
		if f.Kind == flowfile.Chart {
			key = d.selected.Get()
		} else {
			key = d.element.Get()
		}
		core.Untracked(cx, func() bool {
			if key != "" {
				containerSel.Set("")
				reveal(key)
				if !treeSel.Has(key) {
					treeSel.Set(key)
				}
				return true
			}
			// Keep a screen or flow root selected while it still exists.
			if c := containerSel.GetUntracked(); c != "" {
				valid := false
				if i, ok := parseScreenLayer(c); ok && f.Kind != flowfile.Chart && i < len(f.Screens) {
					valid = true
				} else if i, ok := parseFlowLayer(c); ok && f.Kind == flowfile.Chart && i < len(f.Flows) {
					valid = true
				}
				if valid {
					if !treeSel.Has(c) {
						treeSel.Set(c)
					}
					return true
				}
				containerSel.Set("")
			}
			if treeSel.Len() > 0 {
				treeSel.Clear()
			}
			return true
		})
	})

	// Follow clicks in the layers tree on the canvas.
	cx.Effect(func() {
		keys := treeSel.Keys()
		if len(keys) == 0 {
			return
		}
		key, ok := keys[0].(string)
		if !ok || key == "" {
			return
		}
		core.Untracked(cx, func() bool {
			if !hasDoc() {
				return true
			}
			d := e.shown()
			f := d.doc.GetUntracked()
			if _, ok := parseScreenLayer(key); ok {
				containerSel.Set(key)
				if d.element.GetUntracked() != "" {
					d.element.Set("")
				}
				return true
			}
			if _, ok := parseFlowLayer(key); ok {
				containerSel.Set(key)
				if d.selected.GetUntracked() != "" {
					d.selected.Set("")
				}
				return true
			}
			containerSel.Set("")
			if f.Kind == flowfile.Chart {
				if d.selected.GetUntracked() != key {
					d.selected.Set(key)
					e.revealNode(key)
				}
				return true
			}
			if d.element.GetUntracked() != key {
				d.element.Set(key)
			}
			return true
		})
	})

	roots := func() []any {
		if !hasDoc() {
			return nil
		}
		f := e.cur().doc.Get()
		if f.Kind == flowfile.Chart {
			out := make([]any, len(f.Flows))
			for i := range f.Flows {
				out[i] = flowLayerKey(i)
			}
			return out
		}
		out := make([]any, len(f.Screens))
		for i := range f.Screens {
			out[i] = screenLayerKey(i)
		}
		return out
	}

	children := func(raw any) []any {
		key, ok := raw.(string)
		if !ok || !hasDoc() {
			return nil
		}
		f := e.cur().doc.Get()
		if f.Kind == flowfile.Chart {
			if i, ok := parseFlowLayer(key); ok && i < len(f.Flows) {
				nodes := f.Flows[i].Nodes
				out := make([]any, len(nodes))
				for j, n := range nodes {
					out[j] = nodeKey(i, n.ID)
				}
				return out
			}
			return nil
		}
		if i, ok := parseScreenLayer(key); ok && i < len(f.Screens) {
			els := f.Screens[i].UI
			out := make([]any, len(els))
			for j := range els {
				out[j] = elementKey(i, strconv.Itoa(j))
			}
			return out
		}
		if screen, path, ok := splitKey(key); ok && screen < len(f.Screens) {
			if el, ok := flowfile.ElementAt(f.Screens[screen].UI, path); ok && len(el.Children) > 0 {
				out := make([]any, len(el.Children))
				for j := range el.Children {
					out[j] = elementKey(screen, path+"."+strconv.Itoa(j))
				}
				return out
			}
		}
		return nil
	}

	labelOf := func(raw any) string {
		key, ok := raw.(string)
		if !ok || !hasDoc() {
			return ""
		}
		return layerLabel(e.cur().doc.Get(), e.assets.Get(), i18n.Language(cx), key, tr)
	}

	iconOf := func(raw any) (func() *core.SVG, func() core.Color) {
		key, ok := raw.(string)
		if !ok || !hasDoc() {
			return lucide.Square, colors.Muted
		}
		return layerIcon(e.cur().doc.Get(), key, colors)
	}

	sectionHeader := func(title string) core.Node {
		return core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Padding: core.Edges{Left: 12, Right: 12, Top: 10, Bottom: 4}, FlexShrink: core.Shrink(0)},
			Children: []core.Node{
				core.Text{Content: title, Style: ui.TypeCaption.Merge(core.Style{FontWeight: ui.Semibold}), StyleFunc: ui.Colored(colors.Muted)},
			}}
	}

	emptyNote := func(text, testID string) core.Node {
		return core.View{TestID: testID, Style: core.Style{Padding: core.Symmetric(8, 12)}, Children: []core.Node{
			core.Text{Content: text, Style: ui.TypeCaption, StyleFunc: ui.Colored(colors.Muted)},
		}}
	}

	layersTree := ui.Tree{
		TestID:        "layers",
		Label:         tr.Layers(),
		ToggleLabel:   tr.Expand(),
		EstimatedSize: 28,
		Style:         ui.FillRest,
		Selection:     treeSel,
		Roots:         roots,
		Children:      children,
		Expanded: func(raw any) bool {
			key, _ := raw.(string)
			return !collapsed.Get()[key]
		},
		OnExpand: func(raw any, open bool) {
			key, ok := raw.(string)
			if !ok {
				return
			}
			next := maps.Clone(collapsed.GetUntracked())
			if next == nil {
				next = map[string]bool{}
			}
			if open {
				delete(next, key)
			} else {
				next[key] = true
			}
			collapsed.Set(next)
		},
		RowLabel: labelOf,
		Empty:    emptyNote(tr.LayersEmpty(), "layers-empty"),
		Row: func(cx *core.Scope, item ui.TreeItem) core.Node {
			return core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6, FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
				Children: []core.Node{
					core.Dynamic(func(cx *core.Scope) core.Node {
						svg, tint := iconOf(item.Key())
						return ui.Icon(svg, 13, tint)
					}),
					core.Text{ContentFunc: func() string { return labelOf(item.Key()) }, MaxLines: 1,
						Style: ui.TypeBody.Merge(core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}), StyleFunc: ui.Colored(colors.Text)},
					layerBadges(cx, func() layerMarks {
						key, ok := item.Key().(string)
						if !ok || !hasDoc() {
							return layerMarks{}
						}
						return marksOf(e.cur().doc.Get(), key)
					}),
				}}
		},
	}

	selectedElement := func() string {
		if !hasDoc() {
			return ""
		}
		d := e.cur()
		f := d.doc.Get()
		if f.Kind == flowfile.Chart {
			return ""
		}
		key := d.element.Get()
		if _, ok := elementOf(f, key); !ok {
			return ""
		}
		return key
	}

	selectedNode := func() string {
		if !hasDoc() {
			return ""
		}
		d := e.cur()
		f := d.doc.Get()
		if f.Kind != flowfile.Chart {
			return ""
		}
		key := d.selected.Get()
		if _, ok := nodeOf(f, key); !ok {
			return ""
		}
		return key
	}

	propsBody := core.Dynamic(func(cx *core.Scope) core.Node {
		if !hasDoc() {
			return emptyNote(tr.NoSelection(), "properties-empty")
		}
		d := e.cur()
		f := d.doc.Get()
		if f.Kind == flowfile.Chart {
			if key := d.selected.Get(); key != "" {
				if n, ok := nodeOf(f, key); ok {
					return nodeProperties(cx, n, tr)
				}
			}
			if i, ok := parseFlowLayer(containerSel.Get()); ok && i < len(f.Flows) {
				return flowProperties(cx, f.Flows[i], tr)
			}
			return emptyNote(tr.NoSelection(), "properties-empty")
		}
		if key := d.element.Get(); key != "" {
			if el, ok := elementOf(f, key); ok {
				return elementProperties(cx, f, key, el, tr)
			}
		}
		if i, ok := parseScreenLayer(containerSel.Get()); ok && i < len(f.Screens) {
			return screenProperties(cx, f, i, tr)
		}
		return emptyNote(tr.NoSelection(), "properties-empty")
	})

	layersPanel := core.View{
		TestID: "layers-panel",
		Style:  core.Style{Height: core.Pt(layersHeight), MinHeight: core.Pt(layersHeight), FlexShrink: core.Shrink(0), Overflow: core.Hidden},
		StyleFunc: func() core.Style {
			return core.Style{Borders: core.Edges{Bottom: 1}, BorderColors: core.EdgeColors{Bottom: colors.Line()}}
		},
		Children: []core.Node{
			sectionHeader(tr.Layers()),
			layersTree,
		},
	}

	propsPanel := core.View{
		TestID: "properties-panel",
		Style:  ui.FillRest.Merge(core.Style{Overflow: core.Hidden}),
		Children: []core.Node{
			sectionHeader(tr.Properties()),
			ui.ScrollView{
				TestID:       "properties",
				Style:        ui.FillRest,
				EdgeColor:    colors.Surface,
				ContentStyle: core.Style{Padding: core.Edges{Left: 12, Right: 12, Top: 4, Bottom: 12}, Gap: 12},
				Children: []core.Node{
					propsBody,
					core.Show{When: func() bool { return selectedElement() != "" }, Then: func(cx *core.Scope) core.Node {
						return elementRemarkEditor(cx, e, selectedElement, e.a.ask())
					}},
					core.Show{When: func() bool { return selectedNode() != "" }, Then: func(cx *core.Scope) core.Node {
						return nodeNoteEditor(cx, e, selectedNode)
					}},
				},
			},
		},
	}

	style := core.Style{Width: core.Pt(inspectorWidth), MinWidth: core.Pt(inspectorWidth), FlexShrink: core.Shrink(0)}
	if floating {
		style = ui.FillRest.Merge(style)
	}
	return core.View{TestID: "inspector", Style: style,
		StyleFunc: func() core.Style {
			if floating {
				return core.Style{}
			}
			return core.Style{Background: colors.Surface(), Borders: core.Edges{Left: 1}, BorderColors: core.EdgeColors{Left: colors.Line()}}
		},
		Children: []core.Node{layersPanel, propsPanel}}
}

// layerLabel is the display label of a layer row in the tree.
func layerLabel(f flowfile.File, pics assets, lang, key string, tr locales.Messages) string {
	if f.Kind == flowfile.Chart {
		if i, ok := parseFlowLayer(key); ok && i < len(f.Flows) {
			fl := f.Flows[i]
			if name := pics.named(lang, fl.Key, fl.Name); name != "" {
				return name
			}
			if fl.ID != "" {
				return fl.ID
			}
			return tr.Flows()
		}
		if n, ok := nodeOf(f, key); ok {
			if n.Label != "" {
				return n.Label
			}
			return n.ID
		}
		return ""
	}
	if i, ok := parseScreenLayer(key); ok && i < len(f.Screens) {
		s := f.Screens[i]
		if name := pics.named(lang, s.Key, s.Name); name != "" {
			return name
		}
		if s.ID != "" {
			return s.ID
		}
		return string(f.Kind)
	}
	el, ok := elementOf(f, key)
	if !ok {
		return ""
	}
	if name := el.Attr("name"); name != "" {
		return name
	}
	switch el.Kind {
	case "text":
		if k := el.Attr("key"); k != "" {
			return pics.say(lang, k, el.Text)
		}
		if el.Text != "" {
			return el.Text
		}
	case "use", "icon", "slot", "fill":
		if el.Text != "" {
			return el.Text
		}
	case "image":
		if el.Text != "" {
			return el.Text
		}
		if src := el.Attr("src"); src != "" {
			return src
		}
	case "box":
		if out := el.Attr("outlet"); out != "" {
			return out
		}
		if panel := el.Attr("panel"); panel != "" {
			return panel
		}
	}
	return el.Kind
}

// layerIcon is the icon and tint of a layer row in the tree.
func layerIcon(f flowfile.File, key string, colors ui.Colors) (func() *core.SVG, func() core.Color) {
	if f.Kind == flowfile.Chart {
		if _, ok := parseFlowLayer(key); ok {
			return lucide.Workflow, colors.Muted
		}
		if n, ok := nodeOf(f, key); ok {
			switch n.Kind {
			case "start":
				return lucide.Play, colors.Up
			case "end":
				return lucide.Flag, colors.Danger
			case "decision":
				return lucide.Split, colors.Warn
			case "data":
				return lucide.Database, colors.Info
			case "note":
				return lucide.StickyNote, colors.Muted
			}
			return lucide.ListChecks, colors.Accent
		}
		return lucide.ListChecks, colors.Muted
	}
	if i, ok := parseScreenLayer(key); ok && i < len(f.Screens) {
		if f.Kind == flowfile.Component {
			return lucide.Component, colors.Muted
		}
		if f.Screens[i].In != "" {
			return lucide.PanelsTopLeft, colors.Muted
		}
		return deviceIcon(f.Screens[i].Device), colors.Muted
	}
	el, ok := elementOf(f, key)
	if !ok {
		return lucide.Square, colors.Muted
	}
	switch el.Kind {
	case "box":
		if el.Attr("outlet") != "" {
			return lucide.Frame, colors.Muted
		}
		return lucide.Square, colors.Muted
	case "text":
		return lucide.Type, colors.Muted
	case "icon":
		return lucide.Shapes, colors.Muted
	case "image":
		return lucide.Image, colors.Muted
	case "svg":
		return lucide.PenTool, colors.Muted
	case "use":
		return lucide.Component, ui.Fixed(componentColor)
	case "slot":
		return lucide.SquareDashed, colors.Muted
	case "fill":
		return lucide.SquarePlus, colors.Muted
	}
	return lucide.Square, colors.Muted
}

// propRow shows a compact key-value property on one row.
func propRow(cx *core.Scope, label, value string, code bool, testID string) core.Node {
	colors := ui.ColorsOf(cx)
	valStyle := ui.TypeBody
	if code {
		valStyle = ui.TypeCode
	}
	return core.View{TestID: testID, Style: core.Style{Direction: core.Row, AlignItems: core.AlignStart, Gap: 8}, Children: []core.Node{
		core.Text{Content: label, Style: ui.TypeCaption.Merge(core.Style{Width: core.Pt(64), FlexShrink: core.Shrink(0)}), StyleFunc: ui.Colored(colors.Muted)},
		core.Text{Content: value, Style: valStyle.Merge(core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}), StyleFunc: ui.Colored(colors.Text)},
	}}
}

// propBlock shows a label above a full-width wrapping value.
func propBlock(cx *core.Scope, label, value string, code bool, testID string) core.Node {
	colors := ui.ColorsOf(cx)
	valStyle := ui.TypeBody
	if code {
		valStyle = ui.TypeCode
	}
	return core.View{TestID: testID, Style: core.Style{Gap: 2}, Children: []core.Node{
		core.Text{Content: label, Style: ui.TypeCaption, StyleFunc: ui.Colored(colors.Muted)},
		core.Text{Content: value, Style: valStyle.Merge(core.Style{MinWidth: core.Pt(0)}), StyleFunc: ui.Colored(colors.Text)},
	}}
}

// elementProperties renders the properties of a selected design or component element.
func elementProperties(cx *core.Scope, f flowfile.File, key string, el flowfile.Element, tr locales.Messages) core.Node {
	rows := []core.Node{
		propRow(cx, tr.PropKind(), el.Kind, true, "prop-kind"),
		propRow(cx, tr.PropPath(), keyLabel(f, key), true, "prop-path"),
	}
	if el.Text != "" {
		switch el.Kind {
		case "use":
			rows = append(rows, propRow(cx, tr.PropComponent(), el.Text, true, "prop-text"))
		case "icon":
			rows = append(rows, propRow(cx, tr.PropIcon(), el.Text, true, "prop-text"))
		case "slot", "fill":
			rows = append(rows, propRow(cx, tr.PropSlot(), el.Text, true, "prop-text"))
		case "svg":
			rows = append(rows, propBlock(cx, tr.PropText(), el.Text, true, "prop-text"))
		default:
			rows = append(rows, propBlock(cx, tr.PropText(), el.Text, false, "prop-text"))
		}
	}
	type attrSpec struct {
		key   string
		label string
		code  bool
		block bool
	}
	ordered := []attrSpec{
		{"name", tr.PropName(), true, false},
		{"key", tr.PropKey(), true, false},
		{"src", tr.PropSrc(), true, true},
		{"outlet", tr.PropOutlet(), true, false},
		{"panel", tr.PropPanel(), true, false},
		{"glass", tr.PropGlass(), true, false},
		{"mode", tr.PropMode(), true, false},
		{"tap", tr.PropTap(), true, true},
		{"class", tr.PropClass(), true, true},
	}
	seen := map[string]bool{"comment": true, "note": true}
	for _, spec := range ordered {
		seen[spec.key] = true
		v := el.Attr(spec.key)
		if v == "" {
			continue
		}
		if spec.block {
			rows = append(rows, propBlock(cx, spec.label, v, spec.code, "prop-"+spec.key))
		} else {
			rows = append(rows, propRow(cx, spec.label, v, spec.code, "prop-"+spec.key))
		}
	}
	for _, k := range slices.Sorted(maps.Keys(el.Attrs)) {
		if seen[k] || el.Attrs[k] == "" {
			continue
		}
		rows = append(rows, propBlock(cx, k, el.Attrs[k], true, "prop-"+k))
	}
	return core.View{Style: core.Style{Gap: 8}, Children: rows}
}

// screenProperties renders the properties of a selected screen or component root.
func screenProperties(cx *core.Scope, f flowfile.File, idx int, tr locales.Messages) core.Node {
	s := f.Screens[idx]
	rows := []core.Node{
		propRow(cx, tr.PropKind(), string(f.Kind), true, "prop-kind"),
	}
	if s.ID != "" {
		rows = append(rows, propRow(cx, tr.PropID(), s.ID, true, "prop-id"))
	}
	if s.Name != "" {
		rows = append(rows, propRow(cx, tr.PropName(), s.Name, false, "prop-name"))
	}
	if s.Key != "" {
		rows = append(rows, propRow(cx, tr.PropKey(), s.Key, true, "prop-key"))
	}
	if f.Kind == flowfile.Design {
		dev := s.Device
		if dev == "" {
			dev = "phone"
		}
		rows = append(rows, propRow(cx, tr.PropDevice(), dev, false, "prop-device"))
	}
	if w, h := f.Size(idx); w > 0 || h > 0 {
		rows = append(rows, propRow(cx, tr.PropSize(), fmt.Sprintf("%d × %d", w, h), true, "prop-size"))
	}
	if s.In != "" {
		rows = append(rows, propRow(cx, tr.PropIn(), s.In, true, "prop-in"))
	}
	if s.Mode != "" {
		rows = append(rows, propRow(cx, tr.PropMode(), s.Mode, true, "prop-mode"))
	}
	if s.Class != "" {
		rows = append(rows, propBlock(cx, tr.PropClass(), s.Class, true, "prop-class"))
	}
	if s.Backdrop != "" {
		rows = append(rows, propBlock(cx, tr.PropBackdrop(), s.Backdrop, true, "prop-backdrop"))
	}
	if len(s.Variants) > 0 {
		ids := make([]string, len(s.Variants))
		for i, v := range s.Variants {
			ids[i] = v.ID
		}
		rows = append(rows, propBlock(cx, tr.PropVariants(), strings.Join(ids, ", "), true, "prop-variants"))
	}
	return core.View{Style: core.Style{Gap: 8}, Children: rows}
}

// flowProperties renders the properties of a selected flow root.
func flowProperties(cx *core.Scope, fl flowfile.Flow, tr locales.Messages) core.Node {
	var rows []core.Node
	if fl.ID != "" {
		rows = append(rows, propRow(cx, tr.PropID(), fl.ID, true, "prop-id"))
	}
	if fl.Name != "" {
		rows = append(rows, propRow(cx, tr.PropName(), fl.Name, false, "prop-name"))
	}
	if fl.Key != "" {
		rows = append(rows, propRow(cx, tr.PropKey(), fl.Key, true, "prop-key"))
	}
	dir := tr.DirectionDown()
	if fl.Direction == flowfile.Right {
		dir = tr.LeftToRight()
	}
	rows = append(rows, propRow(cx, tr.PropDirection(), dir, false, "prop-direction"))
	return core.View{Style: core.Style{Gap: 8}, Children: rows}
}

// nodeProperties renders the properties of a selected flow node.
func nodeProperties(cx *core.Scope, n flowfile.Node, tr locales.Messages) core.Node {
	kind := n.Kind
	if kind == "" {
		kind = "task"
	}
	rows := []core.Node{
		propRow(cx, tr.PropID(), n.ID, true, "prop-id"),
		propRow(cx, tr.PropKind(), kind, true, "prop-kind"),
	}
	if n.Label != "" {
		rows = append(rows, propBlock(cx, tr.PropLabel(), n.Label, false, "prop-label"))
	}
	if n.Status != "" {
		rows = append(rows, propRow(cx, tr.PropStatus(), statusLabel(n.Status, tr), false, "prop-status"))
	}
	return core.View{Style: core.Style{Gap: 8}, Children: rows}
}

// layerMarks says which indicators appear on the right of a layer row.
type layerMarks struct {
	comment, note, tap bool
}

func marksOf(f flowfile.File, key string) layerMarks {
	if f.Kind == flowfile.Chart {
		if n, ok := nodeOf(f, key); ok {
			return layerMarks{note: n.Note != ""}
		}
		return layerMarks{}
	}
	el, ok := elementOf(f, key)
	if !ok {
		return layerMarks{}
	}
	_, hasTap := el.Tap()
	if !hasTap {
		for _, o := range el.Overrides() {
			if o.Attr == "tap" && o.Value != "" {
				hasTap = true
				break
			}
		}
	}
	return layerMarks{
		comment: el.Attr("comment") != "",
		note:    el.Attr("note") != "",
		tap:     hasTap,
	}
}

func layerBadges(cx *core.Scope, marks func() layerMarks) core.Node {
	colors := ui.ColorsOf(cx)
	badge := func(show func() bool, icon func() *core.SVG, color func() core.Color, testID string) core.Node {
		return core.Show{When: show, Then: func(*core.Scope) core.Node {
			return core.View{TestID: testID, Style: core.Style{FlexShrink: core.Shrink(0)}, Children: []core.Node{
				ui.Icon(icon, 12, color),
			}}
		}}
	}
	return core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 4, FlexShrink: core.Shrink(0)}, Children: []core.Node{
		badge(func() bool { return marks().tap }, lucide.MousePointerClick, colors.Muted, "layer-badge-tap"),
		badge(func() bool { return marks().note }, lucide.StickyNote, colors.Warn, "layer-badge-note"),
		badge(func() bool { return marks().comment }, lucide.MessageSquare, colors.Accent, "layer-badge-comment"),
	}}
}

// elementRemarkEditor edits the comment and note on the selected design
// or component element.
func elementRemarkEditor(cx *core.Scope, e *Editor, key func() string, ask func(prompt string)) core.Node {
	tr := locales.For(cx)
	colors := ui.ColorsOf(cx)
	element := func() flowfile.Element {
		el, _ := elementOf(e.cur().doc.Get(), key())
		return el
	}
	path := func() string { return core.Untracked(cx, key) }
	comment := core.NewMemo(cx, func() string { return element().Attr("comment") })
	note := core.NewMemo(cx, func() string { return element().Attr("note") })
	draft, noteDraft := core.NewSignal(cx, ""), core.NewSignal(cx, "")
	cx.Effect(func() {
		key()
		c, n := comment.Get(), note.Get()
		core.Untracked(cx, func() bool { draft.Set(c); noteDraft.Set(n); return true })
	})
	text := func() string { return strings.TrimSpace(draft.Get()) }
	noteText := func() string { return strings.TrimSpace(noteDraft.Get()) }
	changed := func() bool { return text() != comment.Get() || noteText() != note.Get() }
	save := func() {
		e.shown().annotate(path(), map[string]string{"comment": core.Untracked(cx, text), "note": core.Untracked(cx, noteText)})
	}
	section := func(icon func() *core.SVG, title string, has func() bool, remove core.Node, input core.Node) core.Node {
		return core.View{Style: core.Style{Gap: 6}, Children: []core.Node{
			core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6, MinHeight: core.Pt(24)}, Children: []core.Node{
				ui.Icon(icon, 13, colors.Muted),
				core.Text{Content: title, Style: ui.TypeCaption.Merge(core.Style{FontWeight: ui.Semibold}), StyleFunc: ui.Colored(colors.Muted)},
				ui.Spacer{},
				core.Show{When: has, Then: func(*core.Scope) core.Node { return remove }},
			}},
			input,
		}}
	}
	return core.View{Style: core.Style{Padding: core.Edges{Top: 10}, Gap: 10},
		StyleFunc: func() core.Style {
			return core.Style{Borders: core.Edges{Top: 1}, BorderColors: core.EdgeColors{Top: colors.Line()}}
		},
		Children: []core.Node{
			section(lucide.MessageSquare, tr.Comment(), func() bool { return comment.Get() != "" },
				ui.IconButton{Icon: lucide.Trash, Label: tr.RemoveComment(), TestID: "inspector-comment-remove",
					Disabled: e.Working, OnPress: func() { e.shown().setComment(path(), "") }},
				ui.Input{Value: draft.Get, OnChange: draft.Set, OnSubmit: func(string) { save() },
					Disabled: e.Working, Placeholder: tr.CommentPlaceholder(), Label: tr.Comment(), TestID: "inspector-comment-input"}),
			section(lucide.StickyNote, tr.Note(), func() bool { return note.Get() != "" },
				ui.IconButton{Icon: lucide.Trash, Label: tr.RemoveNote(), TestID: "inspector-note-remove",
					Disabled: e.Working, OnPress: func() { e.shown().setNote(path(), "") }},
				ui.Input{Value: noteDraft.Get, OnChange: noteDraft.Set, OnSubmit: func(string) { save() },
					Disabled: e.Working, Placeholder: tr.NotePlaceholder(), Label: tr.Note(), TestID: "inspector-note-input"}),
			core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6}, Children: []core.Node{
				ui.Spacer{},
				ui.Button{Text: tr.SaveComment(), Variant: ui.ButtonOutline, Size: ui.SizeSmall, TestID: "inspector-remark-save",
					Disabled: func() bool { return e.Working() || !changed() }, OnPress: save},
				core.Show{When: func() bool { return ask != nil }, Then: func(*core.Scope) core.Node {
					return ui.Button{Text: tr.AskAssistant(), Icon: lucide.Sparkles, Variant: ui.ButtonPrimary, Size: ui.SizeSmall, TestID: "inspector-comment-ask",
						Disabled: func() bool { return e.Working() || text() == "" },
						OnPress: func() {
							save()
							ask(resolvePrompt(tr, e.shown().doc.GetUntracked(), path(), core.Untracked(cx, text)))
						}}
				}},
			}},
		}}
}

// nodeNoteEditor edits the note on the selected flow node.
func nodeNoteEditor(cx *core.Scope, e *Editor, key func() string) core.Node {
	tr := locales.For(cx)
	colors := ui.ColorsOf(cx)
	note := core.NewMemo(cx, func() string {
		n, _ := nodeOf(e.cur().doc.Get(), key())
		return n.Note
	})
	draft := core.NewSignal(cx, "")
	cx.Effect(func() {
		key()
		n := note.Get()
		core.Untracked(cx, func() bool { draft.Set(n); return true })
	})
	text := func() string { return strings.TrimSpace(draft.Get()) }
	changed := func() bool { return text() != note.Get() }
	path := func() string { return core.Untracked(cx, key) }
	save := func() { e.shown().setNodeNote(path(), core.Untracked(cx, text)) }
	return core.View{Style: core.Style{Padding: core.Edges{Top: 10}, Gap: 8},
		StyleFunc: func() core.Style {
			return core.Style{Borders: core.Edges{Top: 1}, BorderColors: core.EdgeColors{Top: colors.Line()}}
		},
		Children: []core.Node{
			core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6, MinHeight: core.Pt(24)}, Children: []core.Node{
				ui.Icon(lucide.StickyNote, 13, colors.Muted),
				core.Text{Content: tr.Note(), Style: ui.TypeCaption.Merge(core.Style{FontWeight: ui.Semibold}), StyleFunc: ui.Colored(colors.Muted)},
				ui.Spacer{},
				core.Show{When: func() bool { return note.Get() != "" }, Then: func(*core.Scope) core.Node {
					return ui.IconButton{Icon: lucide.Trash, Label: tr.RemoveNote(), TestID: "inspector-node-note-remove",
						Disabled: e.Working, OnPress: func() { e.shown().setNodeNote(path(), "") }}
				}},
			}},
			ui.Input{Value: draft.Get, OnChange: draft.Set, OnSubmit: func(string) { save() },
				Disabled: e.Working, Placeholder: tr.NotePlaceholder(), Label: tr.Note(), TestID: "inspector-node-note-input"},
			core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6}, Children: []core.Node{
				ui.Spacer{},
				ui.Button{Text: tr.SaveComment(), Variant: ui.ButtonOutline, Size: ui.SizeSmall, TestID: "inspector-node-note-save",
					Disabled: func() bool { return e.Working() || !changed() }, OnPress: save},
			}},
		}}
}

func statusLabel(status string, tr locales.Messages) string {
	switch status {
	case "todo":
		return tr.StatusTodo()
	case "doing":
		return tr.StatusDoing()
	case "done":
		return tr.StatusDone()
	case "blocked":
		return tr.StatusBlocked()
	case "skipped":
		return tr.StatusSkipped()
	}
	return status
}
