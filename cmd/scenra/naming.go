package main

import (
	"context"
	"errors"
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
	// one never is, and those whose first message waits for the API key.
	fresh map[string]bool
	// failure is why naming last failed, "" once it succeeds.
	failure *core.Signal[string]
	// tested is the title the settings' test got, "" until it gets one.
	tested *core.Signal[string]
	// testing says the settings' test is waiting for its title, which run tells from the tests pressed before it.
	testing *core.Signal[bool]
	run     int
	key     *namingKey
}

func newNamer(cx *core.Scope, m *chatview.Model) *namer {
	n := &namer{cx: cx, m: m, fresh: map[string]bool{}, failure: core.NewSignal(cx, ""), tested: core.NewSignal(cx, ""),
		testing: core.NewSignal(cx, false), key: newNamingKey(cx, cx.Secrets())}
	// The key's arrival looks again at the conversations that waited for it.
	cx.Effect(func() {
		s := m.State()
		n.key.loaded.Get()
		cx.Untrack(func() { n.look(s) })
	})
	return n
}

// secretStore is where the API key is kept safe: the app's Secrets, or a test's.
type secretStore interface {
	Get(account string) (string, bool, error)
	Set(account, value string) error
	Delete(account string) error
}

// namingKey is the naming model's API key, which the secure store keeps. Where the store cannot keep it, plain storage does, as releases before kept every key, so a key is never lost; the next start moves it to the store again.
type namingKey struct {
	cx    *core.Scope
	store secretStore
	// value is the key as typed, and loaded says the store answered with it.
	value  *core.Signal[string]
	loaded *core.Signal[bool]
	// failure is why the store last failed, the zero value once it succeeds.
	failure *core.Signal[keyFailure]
	// edited says the user changed the key before the store answered with it.
	edited bool
	// keeping says a goroutine is writing the key to the store, which writes want, the latest key typed, until it is nil, so the keys typed meanwhile land in order.
	mu      sync.Mutex
	keeping bool
	want    *string
}

// keyFailure is the secure store's error, and whether plain storage keeps the key instead.
type keyFailure struct {
	err   string
	plain bool
}

// newNamingKey reads the API key from store off the engine's goroutine, as the store may wait, such as for the user to allow it. A key in plain storage, which an earlier release or a store that failed left there, moves to the store, and leaves the plain storage once it is there.
func newNamingKey(cx *core.Scope, store secretStore) *namingKey {
	k := &namingKey{cx: cx, store: store, value: core.NewSignal(cx, ""), loaded: core.NewSignal(cx, false), failure: core.NewSignal(cx, keyFailure{})}
	st := cx.Storage()
	plain, moving := st.GetItem(keyNamingKey)
	k.value.Set(plain)
	k.keeping = true
	go k.keep(func() {
		var key string
		var err error
		if moving {
			err = store.Set(keyNamingKey, plain)
		} else if key, _, err = store.Get(keyNamingKey); errors.Is(err, core.ErrSecretsUnavailable) {
			// Without a store there is no key in it: one typed later says so.
			err = nil
		}
		cx.Post(func() {
			k.loaded.Set(true)
			k.failure.Set(keyFailure{errorText(err), moving})
			switch {
			case err != nil:
			case moving:
				st.RemoveItem(keyNamingKey)
			case !k.edited:
				k.value.Set(key)
			}
		})
	})
	return k
}

// set uses key as typed, which it keeps trimmed in the secure store.
func (k *namingKey) set(key string) {
	k.edited = true
	k.value.Set(key)
	key = strings.TrimSpace(key)
	k.mu.Lock()
	k.want = &key
	start := !k.keeping
	k.keeping = true
	k.mu.Unlock()
	if start {
		go k.keep(nil)
	}
}

// keep runs first, then writes the keys set meanwhile to the secure store, on its own goroutine. Plain storage drops its copy once the store holds the key, and keeps the key the store could not.
func (k *namingKey) keep(first func()) {
	if first != nil {
		first()
	}
	st := k.cx.Storage()
	for {
		k.mu.Lock()
		want := k.want
		k.want = nil
		if want == nil {
			k.keeping = false
		}
		k.mu.Unlock()
		if want == nil {
			return
		}
		key := *want
		var err error
		if key == "" {
			err = k.store.Delete(keyNamingKey)
		} else {
			err = k.store.Set(keyNamingKey, key)
		}
		k.cx.Post(func() {
			k.failure.Set(keyFailure{errorText(err), err != nil && key != ""})
			if err == nil || key == "" {
				st.RemoveItem(keyNamingKey)
			} else {
				st.SetItem(keyNamingKey, key)
			}
		})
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
	key := strings.TrimSpace(n.key.value.Get())
	model, _ := st.GetItem(keyNamingModel)
	effort, _ := st.GetItem(keyNamingEffort)
	language := "en"
	if strings.HasPrefix(i18n.Language(n.cx), "zh") {
		language = "zh-Hans"
	}
	return naming.Provider{BaseURL: url, APIKey: key, Model: model, Effort: effort, TitleLanguage: language}
}

// look starts naming the conversations whose first message was sent since
// it last looked, or holds them until the secure store answers with the API key.
func (n *namer) look(s agio.State) {
	fresh := map[string]bool{}
	for _, c := range s.Conversations {
		switch {
		case len(c.Turns) == 0:
			fresh[c.ID] = c.Cursor == "" && !c.Loading
		case n.fresh[c.ID] && !n.key.loaded.Get():
			fresh[c.ID] = true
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
	n.run++
	run := n.run
	n.testing.Set(true)
	n.tested.Set("")
	n.failure.Set("")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), namingTimeout)
		defer cancel()
		named, err := p.Suggest(ctx, namingSample)
		n.cx.Post(func() {
			if run != n.run {
				return
			}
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
	apiKey := ui.Input{Value: n.key.value.Get, Label: tr.NamingKey(), Placeholder: tr.NamingKeyPlaceholder(), Masked: true, Style: wide,
		OnChange: func(text string) { n.key.set(text); n.changed() }}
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
	keyCaption := caption("naming-key-failure", colors.Danger, func() string {
		switch failure := n.key.failure.Get(); {
		case failure.err == "":
		case failure.plain:
			return tr.NamingKeyUnsafe(failure.err)
		default:
			return tr.NamingKeyUnreachable(failure.err)
		}
		return ""
	})
	test := ui.Button{Text: tr.NamingTest(), Variant: ui.ButtonSecondary, TestID: "naming-test", OnPress: n.test,
		Disabled: func() bool { return !n.key.loaded.Get() || !n.provider().Configured() }, Busy: n.testing.Get, BusyLabel: tr.NamingTesting()}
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
			{ID: "apiKey", Title: tr.NamingKey(), Keywords: keywords, Control: core.View{Style: core.Style{Gap: 4, AlignItems: core.AlignEnd}, Children: []core.Node{apiKey, keyCaption}}},
			field(keyNamingModel, tr.NamingModel(), tr.NamingModelPlaceholder()),
			{ID: "effort", Title: tr.NamingEffort(), Keywords: keywords, Control: effort},
			{ID: "test", Title: tr.NamingTestTitle(), Keywords: keywords, Control: core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 12}, Children: []core.Node{outcome, test}}},
		}}}}
}
