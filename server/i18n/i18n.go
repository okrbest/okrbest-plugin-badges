// Package i18n holds the server-side message catalogs of the badges plugin
// and resolves user-facing text for a locale.
package i18n

import (
	"embed"
	"fmt"
	"io/fs"

	goi18n "github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/text/language"
)

//go:embed en.json ko.json
var catalogFiles embed.FS

// catalogNames lists the catalog files. English is first and is the fallback language.
var catalogNames = []string{"en.json", "ko.json"}

var supported = []language.Tag{language.English, language.Korean}

// Func translates a message ID. Arguments, when given, fill printf verbs in the message.
type Func func(id string, args ...any) string

// Translator holds the loaded catalogs.
type Translator struct {
	bundle     *goi18n.Bundle
	matcher    language.Matcher
	localizers map[language.Tag]*goi18n.Localizer
}

// New loads the embedded catalogs.
func New() (*Translator, error) {
	return newFromFS(catalogFiles)
}

func newFromFS(fsys fs.FS) (*Translator, error) {
	bundle := goi18n.NewBundle(language.English)
	for _, name := range catalogNames {
		if _, err := bundle.LoadMessageFileFS(fsys, name); err != nil {
			return nil, fmt.Errorf("failed to load message catalog %s: %w", name, err)
		}
	}

	localizers := make(map[language.Tag]*goi18n.Localizer, len(supported))
	for _, tag := range supported {
		localizers[tag] = goi18n.NewLocalizer(bundle, tag.String())
	}

	return &Translator{
		bundle:     bundle,
		matcher:    language.NewMatcher(supported),
		localizers: localizers,
	}, nil
}

// For returns a translation function for a Mattermost locale such as "ko" or "en".
// Empty or unsupported locales use English.
func (t *Translator) For(locale string) Func {
	tag := t.match(locale)
	return func(id string, args ...any) string {
		msg, ok := t.localize(tag, id)
		if !ok && tag != language.English {
			msg, ok = t.localize(language.English, id)
		}
		if !ok {
			return id
		}
		if len(args) > 0 {
			return fmt.Sprintf(msg, args...)
		}
		return msg
	}
}

func (t *Translator) match(locale string) language.Tag {
	if locale == "" {
		return language.English
	}
	parsed, err := language.Parse(locale)
	if err != nil {
		return language.English
	}
	_, index, confidence := t.matcher.Match(parsed)
	if confidence == language.No {
		return language.English
	}
	return supported[index]
}

func (t *Translator) localize(tag language.Tag, id string) (string, bool) {
	msg, foundTag, err := t.localizers[tag].LocalizeWithTag(&goi18n.LocalizeConfig{MessageID: id})
	if err != nil || foundTag != tag {
		return "", false
	}
	return msg, true
}
