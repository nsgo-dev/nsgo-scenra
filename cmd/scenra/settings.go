package main

import (
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/oneo-me/nsgo-agio/chatview"
	"github.com/oneo-me/nsgo-scenra/cmd/scenra/locales"
)

// statsSwitch turns the usage statistics on or off.
func statsSwitch(cx *core.Scope) core.Node {
	on := core.NewSignal(cx, statsOn(cx))
	return ui.Switch{Checked: on.Get, OnChange: func(v bool) { on.Set(v); setStatsOn(cx, v) },
		Label: locales.For(cx).StatsSend()}
}

// settingsDialog is the settings over the window, whichever tab shows: the language and theme, the agents and their models, the limits of their accounts, the model titling conversations, 3D models with kiln unless k is nil, as in demo builds, the usage statistics and the app's version and links. open and category live outside the views a new language builds again, so the dialog stays on its page.
func settingsDialog(cx *core.Scope, m *chatview.Model, n *namer, k *kiln, open *core.Signal[bool], category *core.Signal[string]) core.Node {
	key := func() string {
		if k == nil {
			return updatesKey(cx)
		}
		return updatesKey(cx) + " " + k.key()
	}
	return chatview.SettingsDialog{Model: m, Open: open, Category: category, Key: key,
		Settings: func(agents []ui.SettingsCategory) []ui.SettingsCategory {
			return settingsCategories(cx, m, n, k, agents)
		}}
}

// searchWords are what a settings row is also found by: words in English, whatever the language shown, and the localized ones, separated by spaces.
func searchWords(localized string, english ...string) []string {
	return append(english, strings.Fields(localized)...)
}

// settingsCategories are Scenra's own categories around the agents'. The
// controls hold their state in scopes of their own, as the page is built
// again when the agents change.
func settingsCategories(cx *core.Scope, m *chatview.Model, n *namer, k *kiln, agents []ui.SettingsCategory) []ui.SettingsCategory {
	tr := locales.For(cx)
	general := ui.SettingsCategory{ID: "general", Title: tr.SettingsGeneral(), Icon: lucide.Settings, Groups: []ui.SettingsGroup{{
		ID: "general", Items: []ui.SettingsItem{{
			ID: "language", Title: tr.LanguageSection(), Keywords: append(searchWords(tr.LanguageKeywords(), "language"), languageNames()...), Control: core.Func(languageSelect),
		}, {
			ID: "theme", Title: tr.Theme(), Keywords: searchWords(tr.ThemeKeywords(), "theme", "appearance", "dark", "light", tr.ThemeLight(), tr.ThemeDark()),
			Control: core.Func(themeSelect),
		}}}}}
	stats := ui.SettingsCategory{ID: "stats", Title: tr.StatsSection(), Icon: lucide.ChartColumn, Groups: []ui.SettingsGroup{{
		ID: "stats", Items: []ui.SettingsItem{{
			ID: "send", Title: tr.StatsSend(), Description: tr.StatsDetail(), Keywords: searchWords(tr.StatsKeywords(), "statistics", "privacy"), Control: core.Func(statsSwitch),
		}}}}}
	out := append([]ui.SettingsCategory{general}, agents...)
	out = append(out, accountsSettings(cx, m), namingSettings(cx, n))
	if k != nil {
		out = append(out, kilnSettings(cx, k))
	}
	return append(out, stats, aboutSettings(cx))
}

// accountsSettings are the limits of the agents' accounts signed in, which
// tell when one runs out or its sign-in expired, as Agio's own app shows in
// its sidebar.
func accountsSettings(cx *core.Scope, m *chatview.Model) ui.SettingsCategory {
	tr := locales.For(cx)
	return ui.SettingsCategory{ID: "accounts", Title: tr.AccountsSection(), Icon: lucide.CircleUser, Groups: []ui.SettingsGroup{{
		ID: "accounts", Title: tr.UsageLimits(), Items: []ui.SettingsItem{{
			ID: "limits", Title: tr.UsageLimits(), Keywords: []string{"accounts", "quota", "limits", "usage", "sign in"},
			Content: core.Func(func(cx *core.Scope) core.Node { return accountLimits(cx, m) }),
		}}}}}
}

// accountLimits are the accounts' limits, or a note that none are read.
// Only whether there are any builds it again; Quotas follows the rest.
func accountLimits(cx *core.Scope, m *chatview.Model) core.Node {
	some := core.NewMemo(cx, func() bool { return len(m.State().Quotas) > 0 })
	return core.Dynamic(func(cx *core.Scope) core.Node {
		if !some.Get() {
			empty := ui.Text(locales.For(cx).AccountsEmpty(), 13, ui.Regular, ui.ColorsOf(cx).Muted)
			empty.Style.Padding = core.All(12)
			return empty
		}
		return chatview.Quotas{Model: m}
	})
}
