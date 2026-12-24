package scenraview

import (
	"os"

	"github.com/nsgo-dev/nsgo/base/camera"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/nsgo-dev/nsgo-scenra/flowfile"
	"github.com/nsgo-dev/nsgo-scenra/flowproject"
	"github.com/nsgo-dev/nsgo-scenra/scenraview/locales"
)

// Preview shows a Scenra file read-only on a pan-and-zoom canvas, as a
// QuickLook preview or viewer pane: when Path is set and Source is empty it
// reads the file and resolves Project from ProjectOf(Path), falling back
// gracefully when the surrounding project cannot be read (such as inside a
// sandboxed QuickLook extension). Broken or unreadable files show the error
// state instead of a blank canvas.
type Preview struct {
	Path    string
	Source  string
	Project string
	// Models, when set, draws the 3D models, placeholders without it.
	Models Models
	TestID string
	Style  core.Style
}

// Render implements core.Node.
func (p Preview) Render(cx *core.Scope) core.Node {
	tr := locales.For(cx)

	source := p.Source
	project := p.Project
	if p.Path != "" {
		if source == "" {
			data, err := os.ReadFile(p.Path)
			if err != nil {
				return previewBroken(cx, p.TestID, p.Style, err.Error())
			}
			source = string(data)
		}
		if project == "" {
			project = flowproject.ProjectOf(p.Path)
		}
	}

	f, err := flowfile.Parse(source)
	if err != nil {
		return previewBroken(cx, p.TestID, p.Style, err.Error())
	}

	bg := ui.ColorInset
	if f.Kind == flowfile.Chart {
		bg = core.ColorBackground
		if !hasFlowNodes(f) {
			return previewEmpty(p.TestID, p.Style, bg, tr.FlowEmpty())
		}
	} else if len(f.Screens) == 0 {
		return previewEmpty(p.TestID, p.Style, bg, tr.DesignEmpty())
	}

	c := &camera.State{}
	tool := func(icon func() *core.SVG, label string, press func(), testID string) core.Node {
		return ui.IconButton{Icon: icon, Label: label, OnPress: press, TestID: testID}
	}
	toolbar := canvasToolbar(cx, nil,
		tool(lucide.ZoomOut, tr.ZoomOut(), c.ZoomOut, "preview-zoom-out"),
		tool(lucide.ZoomIn, tr.ZoomIn(), c.ZoomIn, "preview-zoom-in"),
		tool(lucide.Scan, tr.Fit(), c.Fit, "preview-fit"),
	)

	canvas := camera.View{
		TestID:    "preview-camera",
		State:     c,
		FitMargin: designFitMargin,
		Content:   Still{Source: source, Project: project, Models: p.Models, drafts: true, TestID: "preview-still"},
		Children:  []core.Node{toolbar},
	}
	return core.View{
		TestID:   p.TestID,
		Style:    ui.FillRest.Merge(core.Style{Overflow: core.Hidden}).Merge(p.Style).Merge(core.Style{Background: bg}),
		NoFocus:  true,
		Children: []core.Node{canvas},
	}
}

func hasFlowNodes(f flowfile.File) bool {
	for _, flow := range f.Flows {
		if len(flow.Nodes) > 0 {
			return true
		}
	}
	return false
}

func previewBroken(cx *core.Scope, testID string, style core.Style, problem string) core.Node {
	tr := locales.For(cx)
	return core.View{
		TestID: testID,
		Style:  ui.FillRest.Merge(core.Style{AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Padding: core.All(32), Gap: 12}).Merge(style).Merge(core.Style{Background: core.ColorBackground}),
		Children: []core.Node{
			core.View{
				TestID: "file-broken",
				Style:  core.Style{AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Gap: 12},
				Children: []core.Node{
					core.Icon{SVG: lucide.FileExclamationPoint(), Style: core.Style{Width: core.Pt(32), Height: core.Pt(32), Color: core.ColorDanger}},
					core.Text{Content: tr.FileBroken(), Style: core.Style{FontSize: 15, FontWeight: ui.Semibold, Color: core.ColorText}},
					core.Text{
						Content: problem,
						TestID:  "file-problem",
						Style:   ui.TypeCode.Merge(core.Style{TextAlign: core.TextAlignCenter, MaxWidth: core.Pt(480), Color: core.ColorTextMuted}),
					},
				},
			},
		},
	}
}

func previewEmpty(testID string, style core.Style, bg core.Color, message string) core.Node {
	return core.View{
		TestID: testID,
		Style:  ui.FillRest.Merge(core.Style{AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Padding: core.All(24)}).Merge(style).Merge(core.Style{Background: bg}),
		Children: []core.Node{
			core.Text{Content: message, Style: ui.TypeBody.Merge(core.Style{Color: core.ColorTextMuted})},
		},
	}
}
