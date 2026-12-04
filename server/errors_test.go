package main

import (
	"errors"
	"testing"

	pkgerrors "github.com/pkg/errors"
	"github.com/spf13/pflag"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/larkox/mattermost-plugin-badges/server/i18n"
	"github.com/larkox/mattermost-plugin-badges/server/sqlstore"
)

func testTranslators(t *testing.T) (en, ko i18n.Func) {
	t.Helper()
	tr, err := i18n.New()
	require.NoError(t, err)
	return tr.For("en"), tr.For("ko")
}

func testFlagSet() *pflag.FlagSet {
	fs := pflag.NewFlagSet("", pflag.ContinueOnError)
	fs.StringP("user", "u", "", "")
	return fs
}

func TestParseFlagsKeepsPflagTextInEnglish(t *testing.T) {
	en, ko := testTranslators(t)

	cases := [][]string{
		{"--nope"},
		{"-x"},
		{"--user"},
		{"-u"},
		{"---bad"},
		{"--help"},
		{"-h"},
	}
	for _, args := range cases {
		raw := testFlagSet().Parse(args)
		require.Error(t, raw, "args %v", args)

		err := parseFlags(testFlagSet(), args)
		require.Error(t, err)

		text, ok := knownErrorText(en, err)
		require.True(t, ok, "args %v should be a known error: %v", args, err)
		assert.Equal(t, raw.Error(), text, "English text must match pflag for %v", args)

		koText, ok := knownErrorText(ko, err)
		require.True(t, ok)
		assert.NotEqual(t, raw.Error(), koText, "Korean text must be translated for %v", args)
	}
}

func TestParseFlagsSucceeds(t *testing.T) {
	fs := testFlagSet()
	require.NoError(t, parseFlags(fs, []string{"--user", "alice"}))
	v, _ := fs.GetString("user")
	assert.Equal(t, "alice", v)
}

func TestKnownErrorTextTranslatesSentinels(t *testing.T) {
	en, ko := testTranslators(t)

	cases := map[error]string{
		sqlstore.ErrBadgeNotFound: "badge not found",
		sqlstore.ErrTypeNotFound:  "type not found",
		errInvalidBadge:           "invalid badge",
		errMissingBadgeType:       "missing badge type",
	}
	for sentinel, english := range cases {
		for _, err := range []error{sentinel, pkgerrors.Wrap(sentinel, "context")} {
			text, ok := knownErrorText(en, err)
			require.True(t, ok, "%v", err)
			assert.Equal(t, english, text)

			koText, ok := knownErrorText(ko, err)
			require.True(t, ok)
			assert.NotEqual(t, english, koText)
			assert.NotEmpty(t, koText)
		}
	}
}

func TestKnownErrorTextRejectsOtherErrors(t *testing.T) {
	en, _ := testTranslators(t)
	_, ok := knownErrorText(en, errors.New("pq: connection refused"))
	assert.False(t, ok)
	_, ok = knownErrorText(en, nil)
	assert.False(t, ok)
}

func TestParseFlagsTreatsUnrecognizedFailuresAsUnknown(t *testing.T) {
	en, _ := testTranslators(t)
	fs := pflag.NewFlagSet("", pflag.ContinueOnError)
	fs.Int("count", 0, "")
	err := parseFlags(fs, []string{"--count", "abc"})
	require.Error(t, err)
	_, ok := knownErrorText(en, err)
	assert.False(t, ok, "invalid argument errors are not classified")
}
