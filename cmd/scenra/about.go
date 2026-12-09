package main

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
	"github.com/nsgo-dev/nsgo/updater"

	"github.com/oneo-me/nsgo-scenra/cmd/scenra/locales"
)

// Where the about page's links go.
const (
	websiteURL = "https://scenra.nsgo.dev"
	sourceURL  = "https://github.com/oneo-me/nsgo-scenra"
	issuesURL  = sourceURL + "/issues/new"
	licenseURL = sourceURL + "/blob/main/LICENSE"
	nsgoURL    = "https://github.com/nsgo-dev/nsgo"
)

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
	return v
}

// aboutSettings is the app's version, where to update it, and where it and its source live.
func aboutSettings(cx *core.Scope) ui.SettingsCategory {
	tr := locales.For(cx)
	link := func(id, text, href string) core.Node {
		return ui.Link{Text: text, Href: href, TestID: "about-" + id}
	}
	return ui.SettingsCategory{ID: "about", Title: tr.AboutSection(), Icon: lucide.Info, Groups: []ui.SettingsGroup{{
		ID: "app", Title: tr.AppName(), Items: []ui.SettingsItem{{
			ID: "version", Title: tr.Version(), Description: appVersion(tr), Keywords: []string{"version", "update"},
			Control: ui.Button{Text: tr.CheckForUpdates(), Variant: ui.ButtonSecondary, OnPress: func() { updater.Check(cx) }, TestID: "about-check-updates"},
		}, {
			ID: "website", Title: tr.Website(), Keywords: []string{"website"}, Control: link("website", "scenra.nsgo.dev", websiteURL),
		}, {
			ID: "source", Title: tr.SourceCode(), Keywords: []string{"github", "source"}, Control: link("source", "GitHub", sourceURL),
		}, {
			ID: "issues", Title: tr.ReportIssue(), Keywords: []string{"feedback", "bug", "issue"}, Control: link("issues", "GitHub Issues", issuesURL),
		}, {
			ID: "license", Title: tr.License(), Keywords: []string{"license"}, Control: link("license", "MIT", licenseURL),
		}, {
			ID: "nsgo", Title: tr.BuiltWith(), Keywords: []string{"nsgo"}, Control: link("nsgo", "NSGo", nsgoURL),
		}}}}}
}
