package main

import (
	"errors"
	"regexp"

	"github.com/spf13/pflag"

	"github.com/larkox/mattermost-plugin-badges/server/i18n"
	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

// flagError is a command argument error that can be shown to the user in their language.
type flagError struct {
	key  string
	args []any
	raw  error
}

func (e *flagError) Error() string { return e.raw.Error() }

func (e *flagError) Unwrap() error { return e.raw }

// flagErrorPatterns classify pflag v1.0.5 parse errors, which carry no type.
// The English catalog text equals the pflag text.
var flagErrorPatterns = []struct {
	pattern *regexp.Regexp
	key     string
}{
	{regexp.MustCompile(`^unknown flag: --(.+)$`), "badges.server.error.flag_unknown"},
	{regexp.MustCompile(`^unknown shorthand flag: '(.+)' in -(.+)$`), "badges.server.error.flag_unknown_shorthand"},
	{regexp.MustCompile(`^flag needs an argument: (.+)$`), "badges.server.error.flag_needs_argument"},
	{regexp.MustCompile(`^bad flag syntax: (.+)$`), "badges.server.error.flag_bad_syntax"},
}

// parseFlags parses command arguments and classifies known parse errors.
func parseFlags(fs *pflag.FlagSet, args []string) error {
	err := fs.Parse(args)
	if err == nil {
		return nil
	}
	if errors.Is(err, pflag.ErrHelp) {
		// Asking for help is a user action, not an unexpected error.
		return &flagError{key: "badges.server.error.flag_help", raw: err}
	}
	for _, p := range flagErrorPatterns {
		m := p.pattern.FindStringSubmatch(err.Error())
		if m == nil {
			continue
		}
		matchArgs := make([]any, 0, len(m)-1)
		for _, s := range m[1:] {
			matchArgs = append(matchArgs, s)
		}
		return &flagError{key: p.key, args: matchArgs, raw: err}
	}
	return err
}

// knownErrors are errors users may see. Their English text equals the error text.
var knownErrors = []struct {
	err error
	key string
}{
	{sqlstore.ErrBadgeNotFound, "badges.server.error.badge_not_found"},
	{sqlstore.ErrTypeNotFound, "badges.server.error.type_not_found"},
	{errInvalidBadge, "badges.server.error.invalid_badge"},
	{errMissingBadgeType, "badges.server.error.missing_badge_type"},
}

// knownErrorText returns the translated text of an error users may see.
// It returns false for other errors, which should be logged and reported as unknown.
func knownErrorText(tr i18n.Func, err error) (string, bool) {
	if err == nil {
		return "", false
	}
	var fe *flagError
	if errors.As(err, &fe) {
		return tr(fe.key, fe.args...), true
	}
	for _, k := range knownErrors {
		if errors.Is(err, k.err) {
			return tr(k.key), true
		}
	}
	return "", false
}
