package scenraview

import (
	"slices"
	"strings"
	"sync"

	"github.com/nsgo-dev/nsgo/i18n"
	"golang.org/x/text/language"
	"golang.org/x/text/language/display"

	"github.com/nsgo-dev/nsgo-scenra/flowproject"
)

// The catalogs of a project's locales folder are read with its pictures,
// among its assets, so every view drawing designs from them redraws as
// one changes. A text naming a message by key= shows it in the language
// the app shows, matched against the catalogs' languages as NSGo matches
// an app's, so a design reads as the app will in the user's language.

// languageDisplayName returns lang's name in itself, falling back to lang.
func languageDisplayName(lang string) string {
	if tag, err := language.Parse(lang); err == nil {
		if name := display.Self.Name(tag); name != "" {
			return name
		}
	}
	return lang
}

// catalogs keeps a catalog per set of languages, which remembers the
// locales it matched.
var catalogs sync.Map // string → *i18n.Catalog

func catalogOf(langs []string) *i18n.Catalog {
	id := strings.Join(langs, " ")
	if c, ok := catalogs.Load(id); ok {
		return c.(*i18n.Catalog)
	}
	c, _ := catalogs.LoadOrStore(id, i18n.NewCatalog(langs[0], langs[1:]...))
	return c.(*i18n.Catalog)
}

// say returns the message key names in the catalog whose language suits
// shown best, or in the languages it falls back to by CLDR's parents, as
// NSGo's messages do; else text, the element's own, else the message in
// the source language, else the key, so a missing message shows.
func say(a flowproject.Assets, shown, key, text string) string {
	langs := a.Languages()
	if len(langs) > 0 {
		for lang := catalogOf(langs).Match(shown); lang != ""; lang = i18n.Parent(lang) {
			if m, ok := a.Messages(lang)[key]; ok {
				return m
			}
		}
	}
	if text != "" {
		return text
	}
	if len(langs) > 0 {
		if m, ok := a.Messages(langs[0])[key]; ok {
			return m
		}
	}
	return key
}

// named is the name a design, component or flow shows by in the language
// shown: the message its key names, as a text's, else its name.
func named(a flowproject.Assets, shown, key, name string) string {
	if key == "" {
		return name
	}
	return say(a, shown, key, name)
}

// localized are files under the names their keys give them in the
// language shown, which the lists group and sort them by.
func localized(files []flowproject.Entry, a flowproject.Assets, shown string) []flowproject.Entry {
	out := slices.Clone(files)
	for i, en := range out {
		out[i].Name = named(a, shown, en.Key, en.Name)
	}
	return out
}
