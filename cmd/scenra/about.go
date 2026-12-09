package main

import (
	_ "embed"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
	"github.com/nsgo-dev/nsgo/updater"

	"github.com/oneo-me/nsgo-scenra/cmd/scenra/locales"
)

// Where the about page's links go.
const (
	websiteURL  = "https://scenra.nsgo.dev"
	sourceURL   = "https://github.com/oneo-me/nsgo-scenra"
	releasesURL = sourceURL + "/releases"
	issuesURL   = sourceURL + "/issues/new"
	licenseURL  = sourceURL + "/blob/main/LICENSE"
	nsgoURL     = "https://github.com/nsgo-dev/nsgo"
)

// aboutIcon is the app's icon at 256 pixels, small enough to embed for the about page's header.
//
//go:embed about-icon.png
var aboutIcon []byte

// appVersion is the version the build carries, marked when it is not a release build.
func appVersion(tr locales.Messages) string {
	app := core.App()
	v := app.Version
	if v == "" {
		v = "?"
	}
	if app.Development {
		return tr.VersionDevelopment(v)
	}
	return tr.VersionValue(v)
}

// aboutSettings is the app's identity and version, where to update it, and where it and its source live.
func aboutSettings(cx *core.Scope) ui.SettingsCategory {
	tr := locales.For(cx)
	link := func(id, title string, icon func() *core.SVG, text, href string, keywords ...string) ui.SettingsItem {
		return ui.SettingsItem{ID: id, Title: title, Keywords: keywords, Leading: aboutIconTile(cx, icon),
			Control: aboutLink(cx, "about-"+id, text, href)}
	}
	return ui.SettingsCategory{ID: "about", Title: tr.AboutSection(), Icon: lucide.Info, Groups: []ui.SettingsGroup{{
		ID: "app", Items: []ui.SettingsItem{{
			ID: "version", Title: tr.Version(), Description: appVersion(tr), Keywords: []string{"version", "update", tr.CheckForUpdates()},
			Content: aboutHeader(cx),
		}},
	}, {
		ID: "links", Items: []ui.SettingsItem{
			link("website", tr.Website(), lucide.Globe, "scenra.nsgo.dev", websiteURL, "website"),
			link("releases", tr.ReleaseNotes(), lucide.ScrollText, "GitHub Releases", releasesURL, "changelog", "release"),
			link("source", tr.SourceCode(), lucide.CodeXml, "GitHub", sourceURL, "github", "source"),
			link("issues", tr.ReportIssue(), lucide.Bug, "GitHub Issues", issuesURL, "feedback", "bug", "issue"),
		},
	}, {
		ID: "legal", Items: []ui.SettingsItem{{
			ID: "license", Title: tr.License(), Keywords: []string{"license", "MIT", "NSGo"}, Content: aboutFooter(cx),
		}},
	}}}
}

// aboutHeader is the app's icon, name and tagline over its version and the check for updates.
func aboutHeader(cx *core.Scope) core.Node {
	tr := locales.For(cx)
	colors := ui.ColorsOf(cx)
	return core.View{TestID: "about-header", Style: core.Style{AlignItems: core.AlignCenter, Padding: core.Edges{Top: 28, Bottom: 24}}, Children: []core.Node{
		core.Image{Source: core.ImageSource{Data: aboutIcon}, Label: tr.AppName(), Style: core.Style{Width: core.Pt(88), Height: core.Pt(88)}},
		core.Text{Content: tr.AppName(), Style: core.Style{FontSize: 24, LineHeight: 30, FontWeight: ui.Semibold, Margin: core.Edges{Top: 14}}},
		core.Text{Content: tr.Tagline(), Style: ui.TypeBody.Merge(core.Style{Margin: core.Edges{Top: 4}}), StyleFunc: ui.Colored(colors.Muted)},
		core.View{TestID: "about-version", Style: core.Style{Margin: core.Edges{Top: 14}, Padding: core.Symmetric(3, 10), CornerRadius: 999},
			StyleFunc: ui.Filled(colors.Inset), Children: []core.Node{
				core.Text{Content: appVersion(tr), Style: ui.TypeCaption, StyleFunc: ui.Colored(colors.Muted)},
			}},
		core.View{Style: core.Style{Margin: core.Edges{Top: 16}}, Children: []core.Node{
			ui.Button{Text: tr.CheckForUpdates(), Icon: lucide.RefreshCw, Variant: ui.ButtonSecondary,
				OnPress: func() { updater.Check(cx) }, TestID: "about-check-updates"},
		}},
	}}
}

// aboutIconTile is a link row's icon on a quiet square.
func aboutIconTile(cx *core.Scope, icon func() *core.SVG) core.Node {
	colors := ui.ColorsOf(cx)
	return core.View{Style: core.Style{Width: core.Pt(28), Height: core.Pt(28), CornerRadius: 7, AlignItems: core.AlignCenter,
		JustifyContent: core.JustifyCenter, FlexShrink: core.Shrink(0)}, StyleFunc: ui.Filled(colors.Inset),
		Children: []core.Node{ui.Icon(icon, 16, colors.Accent)}}
}

// aboutLink is a link row's destination with an arrow saying it leaves the app.
func aboutLink(cx *core.Scope, testID, text, href string) core.Node {
	colors := ui.ColorsOf(cx)
	return core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 4}, Children: []core.Node{
		ui.Link{Text: text, Href: href, TestID: testID},
		ui.Icon(lucide.ArrowUpRight, 14, colors.Muted),
	}}
}

// aboutFooter is the license and what Scenra is built on, in small print.
func aboutFooter(cx *core.Scope) core.Node {
	tr := locales.For(cx)
	colors := ui.ColorsOf(cx)
	text := func(s string) core.Node { return core.Text{Content: s, Style: ui.TypeBody, StyleFunc: ui.Colored(colors.Muted)} }
	link := func(id, s, href string) core.Node { return ui.Link{Text: s, Href: href, TestID: "about-" + id} }
	return core.View{Style: core.Style{AlignItems: core.AlignCenter, Gap: 4, Padding: core.Symmetric(16, 0)}, Children: []core.Node{
		core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6}, Children: []core.Node{
			text(tr.FreeAndOpenSource()), text("·"),
			link("license", tr.License(), licenseURL), text("·"),
			link("nsgo", tr.BuiltWith(), nsgoURL),
		}},
		text("© 2026 ONEO"),
	}}
}
