package main

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/i18n"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
	agio "github.com/oneo-me/nsgo-agio"
	"github.com/oneo-me/nsgo-agio/chatview"
	"github.com/oneo-me/nsgo-agio/naming"

	"github.com/oneo-me/nsgo-scenra/cmd/scenra/locales"
)

// The storage keys of the OpenAI-compatible model titling conversations. keyNamingKey is the API key's account in the secure store, and its key in the storage where releases before it kept it in plain text.
const (
	keyNamingURL    = "naming.baseURL"
	keyNamingKey    = "naming.apiKey"
	keyNamingModel  = "naming.model"
	keyNamingEffort = "naming.effort"
)

// namingSample is the message the settings' test asks a title for.
const namingSample = "Design the screens of an app for ordering coffee"

// namingTimeout bounds how long a conversation waits for its title.
const namingTimeout = 20 * time.Second

// namer titles each new conversation with the naming model once its first
// message is sent. The host has titled it with that message by then, which
// it keeps without a naming model, when naming fails or once its agent
// renamed it.
type namer struct {
	cx *core.Scope
	m  *chatview.Model
	// fresh are the conversations seen with no message, which a resumed
	// one never is.
	fresh map[string]bool
	// failure is why naming last failed, "" once it succeeds.
	failure *core.Signal[string]
	// tested is the title the settings' test got, "" until it gets one.
	tested *core.Signal[string]
	// testing says the settings' test is waiting for its title.
	testing *core.Signal[bool]

	// key is the API key, which the secure store keeps, and keyFailure why the store last failed, "" once it succeeds. edited says the user changed the key before the store answered with it.
	key        *core.Signal[string]
	keyFailure *core.Signal[string]
	edited     bool
	secrets    core.Secrets
	// keeping says a goroutine is writing the key to the secure store, which writes want, the latest key typed, until it is nil, so the keys typed meanwhile land in order.
	mu      sync.Mutex
	keeping bool
	want    *string
}

func newNamer(cx *core.Scope, m *chatview.Model) *namer {
	n := &namer{cx: cx, m: m, fresh: map[string]bool{}, failure: core.NewSignal(cx, ""), tested: core.NewSignal(cx, ""),
		testing: core.NewSignal(cx, false), key: core.NewSignal(cx, ""), keyFailure: core.NewSignal(cx, ""), secrets: cx.Secrets()}
	n.loadKey()
	cx.Effect(func() {
		s := m.State()
		cx.Untrack(func() { n.look(s) })
	})
	return n
}

// loadKey reads the API key from the secure store off the engine's goroutine, as the store may wait, such as for the user to allow it. A key an earlier release kept in plain storage moves to the secure store, and leaves the plain storage once it is there.
func (n *namer) loadKey() {
	st := n.cx.Storage()
	plain, moving := st.GetItem(keyNamingKey)
	n.key.Set(plain)
	n.keeping = true
	go n.keep(func() {
		var key string
		var err error
		if moving {
			err = n.secrets.Set(keyNamingKey, plain)
		} else {
			key, _, err = n.secrets.Get(keyNamingKey)
		}
		n.cx.Post(func() {
			n.keyFailure.Set(errorText(err))
			switch {
			case err != nil:
			case moving:
				st.RemoveItem(keyNamingKey)
			case !n.edited:
				n.key.Set(key)
			}
		})
	})
}

// setKey uses key as typed, which it keeps trimmed in the secure store, never in plain storage, dropping a plain copy that could not move.
func (n *namer) setKey(key string) {
	n.edited = true
	n.key.Set(key)
	n.cx.Storage().RemoveItem(keyNamingKey)
	key = strings.TrimSpace(key)
	n.mu.Lock()
	n.want = &key
	start := !n.keeping
	n.keeping = true
	n.mu.Unlock()
	if start {
		go n.keep(nil)
	}
}

// keep runs first, then writes the keys set meanwhile to the secure store, on its own goroutine.
func (n *namer) keep(first func()) {
	if first != nil {
		first()
	}
	for {
		n.mu.Lock()
		want := n.want
		n.want = nil
		if want == nil {
			n.keeping = false
		}
		n.mu.Unlock()
		if want == nil {
			return
		}
		var err error
		if *want == "" {
			err = n.secrets.Delete(keyNamingKey)
		} else {
			err = n.secrets.Set(keyNamingKey, *want)
		}
		n.cx.Post(func() { n.keyFailure.Set(errorText(err)) })
	}
}

// errorText is err's message, "" for nil.
func errorText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// provider is the naming model the settings chose, titling in the
// interface's language.
func (n *namer) provider() naming.Provider {
	st := n.cx.Storage()
	url, _ := st.GetItem(keyNamingURL)
	key := strings.TrimSpace(n.key.Get())
	model, _ := st.GetItem(keyNamingModel)
	effort, _ := st.GetItem(keyNamingEffort)
	language := "en"
	if strings.HasPrefix(i18n.Language(n.cx), "zh") {
		language = "zh-Hans"
	}
	return naming.Provider{BaseURL: url, APIKey: key, Model: model, Effort: effort, TitleLanguage: language}
}

// look starts naming the conversations whose first message was sent since
// it last looked.
func (n *namer) look(s agio.State) {
	fresh := map[string]bool{}
	for _, c := range s.Conversations {
		switch {
		case len(c.Turns) == 0:
			fresh[c.ID] = c.Cursor == "" && !c.Loading
		case n.fresh[c.ID]:
			if p := n.provider(); p.Configured() {
				go n.name(p, c.ID, c.Title, c.Turns[0].Prompt)
			}
		}
	}
	n.fresh = fresh
}

// name asks for a title, which replaces the one taken from the first
// message unless the conversation was renamed since.
func (n *namer) name(p naming.Provider, id, title, prompt string) {
	ctx, cancel := context.WithTimeout(context.Background(), namingTimeout)
	defer cancel()
	named, err := p.Suggest(ctx, prompt)
	if err == nil {
		b := n.m.Backend()
		if c := b.State().Conversation(id); c != nil && c.Title == title {
			err = b.Choose(id, agio.Choice{Title: &named})
		}
	}
	n.cx.Post(func() {
		if p != n.provider() {
			return
		}
		n.failure.Set(errorText(err))
	})
}

// test asks the naming model for a title of a sample message, which the settings show, or why it failed.
func (n *namer) test() {
	p := n.provider()
	n.testing.Set(true)
	n.tested.Set("")
	n.failure.Set("")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), namingTimeout)
		defer cancel()
		named, err := p.Suggest(ctx, namingSample)
		n.cx.Post(func() {
			n.testing.Set(false)
			if p != n.provider() {
				return
			}
			n.failure.Set(errorText(err))
			if err == nil {
				n.tested.Set(named)
			}
		})
	}()
}

// changed forgets what the last naming and test said, as the settings changed since.
func (n *namer) changed() {
	n.failure.Set("")
	n.tested.Set("")
}

// namingSettings sets the OpenAI-compatible model titling new conversations and its reasoning effort, tests it, and says why naming last failed.
func namingSettings(cx *core.Scope, n *namer) ui.SettingsCategory {
	tr := locales.For(cx)
	st := cx.Storage()
	wide := core.Style{Width: core.Pt(260)}
	keywords := searchWords(tr.NamingKeywords(), "naming", "title", "OpenAI", "model", "API")
	field := func(key, title, placeholder string) ui.SettingsItem {
		return ui.SettingsItem{ID: strings.TrimPrefix(key, "naming."), Title: title, Keywords: keywords, Control: core.Func(func(cx *core.Scope) core.Node {
			initial, _ := st.GetItem(key)
			value := core.NewSignal(cx, initial)
			return ui.Input{Value: value.Get, Label: title, Placeholder: placeholder, Style: wide,
				OnChange: func(text string) {
					value.Set(text)
					if text = strings.TrimSpace(text); text == "" {
						st.RemoveItem(key)
					} else {
						st.SetItem(key, text)
					}
					n.changed()
				}}
		})}
	}
	apiKey := ui.Input{Value: n.key.Get, Label: tr.NamingKey(), Placeholder: tr.NamingKeyPlaceholder(), Masked: true, Style: wide,
		OnChange: func(text string) { n.setKey(text); n.changed() }}
	// An effort is sent only once chosen, as models without reasoning
	// reject one.
	effort := core.Func(func(cx *core.Scope) core.Node {
		initial, _ := st.GetItem(keyNamingEffort)
		effort := core.NewSignal(cx, initial)
		set := func(v string) {
			effort.Set(v)
			if v == "" {
				st.RemoveItem(keyNamingEffort)
			} else {
				st.SetItem(keyNamingEffort, v)
			}
			n.changed()
		}
		names := []string{tr.NamingEffortOff(), tr.NamingEffortLow(), tr.NamingEffortMedium(), tr.NamingEffortHigh(), tr.NamingEffortMax()}
		efforts := make([]ui.Option[string], len(naming.Efforts))
		for i, e := range naming.Efforts {
			efforts[i] = ui.Option[string]{Value: e, Label: names[i]}
		}
		return ui.Select[string]{Options: efforts, Value: effort.Get, OnChange: set, OnClear: func() { set("") },
			Label: tr.NamingEffort(), Placeholder: tr.NamingEffortDefault(), TestID: "naming-effort", Style: wide}
	})
	colors := ui.ColorsOf(cx)
	caption := func(id string, color func() core.Color, text func() string) core.Node {
		return core.Show{When: func() bool { return text() != "" }, Then: func(cx *core.Scope) core.Node {
			return core.Text{TestID: id, Style: ui.TypeCaption.Merge(core.Style{TextAlign: core.TextAlignEnd}), StyleFunc: ui.Colored(color), ContentFunc: text}
		}}
	}
	keyFailure := caption("naming-key-failure", colors.Danger, func() string {
		if failure := n.keyFailure.Get(); failure != "" {
			return tr.NamingKeyUnsafe(failure)
		}
		return ""
	})
	test := ui.Button{Text: tr.NamingTest(), Variant: ui.ButtonSecondary, TestID: "naming-test", OnPress: n.test,
		Disabled: func() bool { return !n.provider().Configured() }, Busy: n.testing.Get, BusyLabel: tr.NamingTesting()}
	outcome := core.View{Style: core.Style{Gap: 4, AlignItems: core.AlignEnd, MaxWidth: core.Pt(320)}, Children: []core.Node{
		caption("naming-tested", colors.Up, func() string {
			if title := n.tested.Get(); title != "" {
				return tr.NamingTested(title)
			}
			return ""
		}),
		caption("naming-failure", colors.Danger, func() string {
			if failure := n.failure.Get(); failure != "" {
				return tr.NamingFailed(failure)
			}
			return ""
		}),
	}}
	return ui.SettingsCategory{ID: "naming", Title: tr.NamingSection(), Description: tr.NamingDetail(), Icon: lucide.Captions,
		Groups: []ui.SettingsGroup{{ID: "naming", Items: []ui.SettingsItem{
			field(keyNamingURL, tr.NamingURL(), naming.DefaultBaseURL),
			// The key's failure sits under its field and the test's outcome before its button, so neither leaves an empty row while there is nothing to say.
			{ID: "apiKey", Title: tr.NamingKey(), Keywords: keywords, Control: core.View{Style: core.Style{Gap: 4, AlignItems: core.AlignEnd}, Children: []core.Node{apiKey, keyFailure}}},
			field(keyNamingModel, tr.NamingModel(), tr.NamingModelPlaceholder()),
			{ID: "effort", Title: tr.NamingEffort(), Keywords: keywords, Control: effort},
			{ID: "test", Title: tr.NamingTestTitle(), Keywords: keywords, Control: core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 12}, Children: []core.Node{outcome, test}}},
		}}}}
}
