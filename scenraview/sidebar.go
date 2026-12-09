package scenraview

import (
	"path/filepath"
	"slices"
	"strconv"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/i18n"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/oneo-me/nsgo-scenra/flowfile"
	"github.com/oneo-me/nsgo-scenra/scenraview/locales"
)

const (
	sidebarWidth                = 240
	sidebarMinWidth core.Points = 180
	sidebarMaxWidth core.Points = 480
)

// deviceIcon is the icon of a design's device.
func deviceIcon(device string) func() *core.SVG {
	switch device {
	case "tablet":
		return lucide.Tablet
	case "desktop":
		return lucide.Monitor
	}
	return lucide.Smartphone
}

// entryIcon is the icon of a file of the tree: a view's, its design's
// device, a component's, a flow's, or one of a file that does not parse.
func entryIcon(en entry) func() *core.SVG {
	switch en.kind {
	case flowfile.Design:
		if isViewFile(en.path) {
			return lucide.PanelsTopLeft
		}
		return deviceIcon(en.screen().Device)
	case flowfile.Component:
		return lucide.Component
	case flowfile.Chart:
		return lucide.Workflow
	}
	return lucide.FileX
}

// variablesItem is the sidebar's ID of the row showing the variables,
// which no file's path can be.
const variablesItem = "\x00variables"

// sidebar is the tabs of the open folder's kinds of files over the files
// of the tab shown, in the groups their names give them, in which
// choosing a file shows it, with the lines Git says each changed; or,
// while no folder is open, a way to open one.
func sidebar(cx *core.Scope, e *Editor, floating bool) core.Node {
	tr := locales.For(cx)
	colors := ui.ColorsOf(cx)
	groups := core.NewMemoFunc(cx, func() []fileGroup {
		return groupFiles(localized(tabFiles(e.tab.Get(), e.files.Get()), e.assets.Get(), i18n.Language(cx)))
	}, func(a, b []fileGroup) bool { return false })
	row := func(cx *core.Scope, en entry, name string) core.Node {
		return core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6, FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
			Children: []core.Node{
				ui.IconOf(entryIcon(en), 14, colors.Muted),
				core.Text{Content: name, MaxLines: 1,
					Style: ui.TypeBody.Merge(core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}), StyleFunc: ui.Colored(colors.Text)},
				core.View{Style: core.Style{FlexGrow: 1}},
				changeCounts(cx, func() (change, bool) { c, ok := e.changes.Get()[en.path]; return c, ok }),
			}}
	}
	variables := ui.SidebarItem{ID: variablesItem, Text: tr.Variables(), TestID: "sidebar-variables",
		Content: core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6, FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
			Children: []core.Node{
				ui.IconOf(lucide.Palette, 14, colors.Muted),
				core.Text{Content: tr.Variables(), MaxLines: 1, Style: ui.TypeBody.Merge(core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}),
					StyleFunc: ui.Colored(colors.Text)},
				core.View{Style: core.Style{FlexGrow: 1}},
				core.Text{ContentFunc: func() string { return strconv.Itoa(len(e.assets.Get().variables().Names)) },
					Style: ui.TypeCaption, StyleFunc: ui.Colored(colors.Muted)},
			}}}
	// The variables show atop the components, or atop the folder's own
	// files when it has none.
	showsVariables := func() bool {
		if !e.HasVariables() {
			return false
		}
		key := e.tab.Get()
		return key == tabComponents || tabProject(key) == "" && !slices.ContainsFunc(e.tabs.Get(), func(t sideTab) bool { return t.key == tabComponents })
	}
	sections := func() []ui.SidebarSection {
		gs := groups.Get()
		out := []ui.SidebarSection{{TestID: "files-top"}}
		if showsVariables() {
			out[0].Items = append(out[0].Items, variables)
		}
		for _, g := range gs {
			var items []ui.SidebarItem
			for _, en := range g.files {
				_, name := groupOf(en.title())
				items = append(items, ui.SidebarItem{ID: en.path, Text: name, TestID: "file", Content: row(cx, en, name), Menu: fileMenu(cx, e, en.path)})
			}
			if g.name == "" {
				out[0].Items = append(out[0].Items, items...)
				continue
			}
			out = append(out, ui.SidebarSection{Title: g.name, Items: items, Collapsible: true, TestID: "group-" + g.name})
		}
		if len(out) == 1 && len(out[0].Items) == 0 {
			note := tr.FilesEmpty()
			switch e.tab.Get() {
			case tabFlows:
				note = tr.FlowsEmpty()
			case tabViews:
				note = tr.ViewsEmpty()
			case tabComponents:
				note = tr.ComponentsNone()
			}
			out[0].Note = core.Text{Content: note, Style: ui.TypeCaption, StyleFunc: ui.Colored(colors.Muted)}
		}
		// An empty section would still take the gap between sections.
		if len(out[0].Items) == 0 && out[0].Note == nil {
			out = out[1:]
		}
		return out
	}
	// The list marks the file shown or the variables while they show, and
	// choosing a file shows it.
	selected := func() string {
		d := e.cur()
		if e.page.Get() == pageVariables {
			return variablesItem
		}
		if d == e.blank {
			return ""
		}
		return e.rel(d.path)
	}
	choose := func(id string) {
		if id == variablesItem {
			e.ShowVariables()
			return
		}
		e.open(filepath.Join(e.root.GetUntracked(), filepath.FromSlash(id)))
	}
	files := core.View{Style: ui.FillRest, Children: []core.Node{
		sideTabs(cx, e),
		ui.Sidebar{TestID: "files", SectionsFunc: sections, Selected: selected, OnSelect: choose},
	}}
	noFolder := core.View{Style: core.Style{Padding: core.Symmetric(8, 12), Gap: 10}, Children: []core.Node{
		core.Text{Content: tr.NoFolder(), Style: ui.TypeCaption, StyleFunc: ui.Colored(colors.Muted)},
		ui.Button{Text: tr.OpenFolder(), Icon: lucide.FolderOpen, Variant: ui.ButtonOutline, OnPress: e.OpenFolder, TestID: "sidebar-open-folder"},
	}}
	style := core.Style{FlexShrink: core.Shrink(0), Padding: core.Edges{Top: 8}}
	if floating {
		// A card stacks its content, which must fill the card's height,
		// not its own, for the files to scroll.
		style = ui.FillRest.Merge(core.Style{Padding: core.Edges{Top: 8}})
	}
	return core.View{TestID: "sidebar", Style: style,
		StyleFunc: func() core.Style {
			w := e.sidebarWidth.Get()
			s := core.Style{Width: core.Pt(w), MinWidth: core.Pt(w)}
			// A floating sidebar is a card's, which draws its edge.
			if floating {
				return s
			}
			return s.Merge(core.Style{Background: colors.Surface(), Borders: core.Edges{Right: 1}, BorderColors: core.EdgeColors{Right: colors.Line()}})
		},
		Children: []core.Node{
			core.Show{When: func() bool { return e.folder.Get() == "" },
				Then: func(*core.Scope) core.Node { return noFolder },
				Else: func(*core.Scope) core.Node { return files }},
			panelResizeHandle(cx, base.Horizontal, base.HandleTrailing, 1, tr.ResizeSidebar(), "sidebar-resize",
				e.sidebarWidth.GetUntracked, e.setSidebarWidth, sidebarWidth),
		}}
}

// fileMenu is the context menu of the file at rel, relative to the open project with slashes: showing it in the platform's file manager, and copying its path, relative to the folder open, as the assistant names it.
func fileMenu(cx *core.Scope, e *Editor, rel string) []core.Node {
	tr := locales.For(cx)
	path := func() string { return filepath.Join(e.root.GetUntracked(), filepath.FromSlash(rel)) }
	reveal := tr.ShowInFileManager()
	switch cx.Env().OS() {
	case core.OSMacOS:
		reveal = tr.RevealInFinder()
	case core.OSWindows:
		reveal = tr.ShowInExplorer()
	}
	return []core.Node{
		ui.MenuItem{Text: reveal, Icon: lucide.FolderOpen, TestID: "file-reveal", OnSelect: func() {
			desktop.RevealFile(cx, path(), func(err error) {
				if err != nil {
					e.toasts.Show(ui.ToastContent{Type: ui.ToastError, Title: tr.RevealFailed(err.Error())})
				}
			})
		}},
		ui.MenuItem{Text: tr.CopyPath(), Icon: lucide.Copy, TestID: "file-copy-path", OnSelect: func() {
			cx.SetClipboard(e.relTo(e.folder.GetUntracked(), path()))
		}},
	}
}

// changeCounts are the lines a file added and removed since the last
// commit, as Git tells them, nothing while it tells none.
func changeCounts(cx *core.Scope, of func() (change, bool)) core.Node {
	colors := ui.ColorsOf(cx)
	count := func(sign string, n func(change) int, color func() core.Color, testID string) core.Node {
		return core.Show{When: func() bool { c, ok := of(); return ok && n(c) > 0 }, Then: func(*core.Scope) core.Node {
			return core.Text{ContentFunc: func() string { c, _ := of(); return sign + strconv.Itoa(n(c)) }, TestID: testID,
				Style: ui.TypeCaption.Merge(core.Style{FlexShrink: core.Shrink(0), FontVariant: core.FontTabularNums}), StyleFunc: ui.Colored(color)}
		}}
	}
	return core.View{Style: core.Style{Direction: core.Row, Gap: 4, FlexShrink: core.Shrink(0)}, Children: []core.Node{
		count("+", func(c change) int { return c.added }, colors.Up, "change-added"),
		count("−", func(c change) int { return c.removed }, colors.Down, "change-removed"),
	}}
}

// workspacePane is the file shown: a design, or a flow chart; or a way to
// open a folder, or what to do in the one open; or the folder's
// components together, or its variables.
func workspacePane(cx *core.Scope, e *Editor) core.Node {
	tr := locales.For(cx)
	colors := ui.ColorsOf(cx)
	message := func(icon func() *core.SVG, text string, actions ...core.Node) core.Node {
		return core.View{Style: core.Style{FlexGrow: 1, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Padding: core.All(32), Gap: 12},
			Children: []core.Node{
				ui.Icon(icon, 32, colors.Muted),
				core.Text{Content: text, Style: core.Style{FontSize: 13, LineHeight: 19, TextAlign: core.TextAlignCenter, MaxWidth: core.Pt(360)},
					StyleFunc: ui.Colored(colors.Muted)},
				core.View{Style: core.Style{Direction: core.Row, Gap: 8, Margin: core.Edges{Top: 4}}, Children: actions},
			}}
	}
	// The flow pane stays while documents change, as remounting a chart
	// trips NSGo; the design covers it while one shows.
	body := core.View{Style: ui.FillRest, Children: []core.Node{
		flowPane(cx, e),
		core.Show{When: func() bool { k := e.cur().doc.Get().Kind; return k == flowfile.Design || k == flowfile.Component }, Then: func(cx *core.Scope) core.Node {
			return core.View{Style: core.Style{Position: core.Absolute, Left: core.Pt(0), Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0)},
				Children: []core.Node{designPane(cx, e)}}
		}},
		core.Show{When: func() bool { return e.cur().unread() }, Then: func(cx *core.Scope) core.Node {
			return core.View{Style: core.Style{Position: core.Absolute, Left: core.Pt(0), Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0)},
				Children: []core.Node{backdrop(e, colors.Background), brokenPane(cx, e, e.a.ask())}}
		}},
	}}
	// The components and the variables cover the document while they show, which stays, as
	// its flow pane must.
	// What floats over the workspace covers its backdrop, which the
	// canvases draw on beyond their frames, laid out clear of it.
	return core.View{Style: ui.FillRest.Merge(core.Style{Overflow: core.Hidden}), StyleFunc: ui.Filled(colors.Inset), Children: []core.Node{core.View{
		StyleFunc: func() core.Style { return ui.FillRest.Merge(core.Style{Margin: e.insets.Get()}) }, Children: []core.Node{
			probeLayer(cx, e),
			core.Show{When: e.empty,
				Then: func(*core.Scope) core.Node {
					return core.Show{When: func() bool { return e.folder.Get() == "" },
						Then: func(*core.Scope) core.Node {
							return message(lucide.FolderOpen, tr.NoFolder(),
								ui.Button{Text: tr.OpenFolder(), Icon: lucide.FolderOpen, Variant: ui.ButtonPrimary, OnPress: e.OpenFolder, TestID: "open-folder-start"})
						},
						Else: func(*core.Scope) core.Node {
							// A folder with no files yet starts with the assistant, which makes them.
							return core.Show{When: func() bool { return len(e.files.Get()) == 0 && e.a.m != nil },
								Then: func(*core.Scope) core.Node {
									return message(lucide.FileStack, tr.NoFileOpen(),
										ui.Button{Text: tr.AskAssistant(), Icon: lucide.Sparkles, Variant: ui.ButtonPrimary, OnPress: e.a.focus, TestID: "ask-assistant-start"})
								},
								Else: func(*core.Scope) core.Node { return message(lucide.FileStack, tr.NoFileOpen()) }}
						}}
				},
				Else: func(*core.Scope) core.Node { return body }},
			core.Show{When: func() bool { return e.page.Get() == pageComponents && e.folder.Get() != "" }, Then: func(cx *core.Scope) core.Node {
				return core.View{Style: core.Style{Position: core.Absolute, Left: core.Pt(0), Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0)},
					Children: []core.Node{showcasePane(cx, e)}}
			}},
			core.Show{When: func() bool { return e.page.Get() == pageVariables && e.folder.Get() != "" }, Then: func(cx *core.Scope) core.Node {
				return core.View{Style: core.Style{Position: core.Absolute, Left: core.Pt(0), Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0)},
					Children: []core.Node{variablesPane(cx, e)}}
			}},
		}}}}
}

// backdrop fills the pane it is first in with color, out under what
// floats over the workspace.
func backdrop(e *Editor, color func() core.Color) core.Node {
	return core.View{NoFocus: true, PointerEvents: core.PointerEventsNone, StyleFunc: func() core.Style {
		in := e.insets.Get()
		return core.Style{Position: core.Absolute, Left: core.Pt(-in.Left), Top: core.Pt(-in.Top), Right: core.Pt(-in.Right), Bottom: core.Pt(-in.Bottom),
			Background: color()}
	}}
}

// overflowing lets a canvas draw beyond its frame, under what floats over
// the workspace, which clips it.
var overflowing = core.Style{Overflow: core.Visible}

// brokenPane tells why the file shown does not parse, as it never has,
// and with ask asks the assistant to fix it; the file shows once it
// parses.
func brokenPane(cx *core.Scope, e *Editor, ask func(prompt string)) core.Node {
	problem := func() string { return e.cur().broken.Get() }
	return problemPane(cx, e, problem, ask, func() string {
		d := e.shown()
		return locales.For(cx).FixFilePrompt(e.rel(d.path), d.broken.GetUntracked())
	}, "file-broken")
}

// problemPane tells problem, why a file of the folder does not read, and with ask asks the assistant to fix it with the prompt fix gives.
func problemPane(cx *core.Scope, e *Editor, problem func() string, ask func(prompt string), fix func() string, testID string) core.Node {
	tr := locales.For(cx)
	colors := ui.ColorsOf(cx)
	return core.View{TestID: testID, Style: core.Style{FlexGrow: 1, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Padding: core.All(32), Gap: 12},
		Children: []core.Node{
			ui.Icon(lucide.FileExclamationPoint, 32, colors.Danger),
			ui.Text(tr.FileBroken(), 15, ui.Semibold, colors.Text),
			core.Text{ContentFunc: problem, TestID: "file-problem", Style: ui.TypeCode.Merge(core.Style{TextAlign: core.TextAlignCenter, MaxWidth: core.Pt(480)}),
				StyleFunc: ui.Colored(colors.Muted)},
			core.Show{When: func() bool { return ask != nil }, Then: func(*core.Scope) core.Node {
				return ui.Button{Text: tr.FixFile(), Icon: lucide.Sparkles, Variant: ui.ButtonPrimary, TestID: "fix-file",
					Disabled: e.Working,
					OnPress:  func() { ask(fix()) }}
			}},
		}}
}
