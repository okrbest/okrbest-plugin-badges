package i18n

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testFS() fstest.MapFS {
	return fstest.MapFS{
		"en.json": {Data: []byte(`[
			{"id": "test.hello", "translation": "Hello"},
			{"id": "test.greet", "translation": "Hello @%s, you have %d badges"},
			{"id": "test.only_en", "translation": "English only"}
		]`)},
		"ko.json": {Data: []byte(`[
			{"id": "test.hello", "translation": "안녕하세요"},
			{"id": "test.greet", "translation": "@%s님, 뱃지가 %d개 있습니다"}
		]`)},
	}
}

func newTestTranslator(t *testing.T) *Translator {
	t.Helper()
	tr, err := newFromFS(testFS())
	require.NoError(t, err)
	return tr
}

func TestForSelectsLanguage(t *testing.T) {
	tr := newTestTranslator(t)

	cases := map[string]string{
		"ko":    "안녕하세요",
		"ko-KR": "안녕하세요",
		"en":    "Hello",
		"en-US": "Hello",
		"":      "Hello",
		"fr":    "Hello",
		"zz-ZZ": "Hello",
	}
	for locale, want := range cases {
		assert.Equal(t, want, tr.For(locale)("test.hello"), "locale %q", locale)
	}
}

func TestForFallsBackToEnglishForMissingKorean(t *testing.T) {
	tr := newTestTranslator(t)
	assert.Equal(t, "English only", tr.For("ko")("test.only_en"))
}

func TestForReturnsIDWhenKeyMissingEverywhere(t *testing.T) {
	tr := newTestTranslator(t)
	assert.Equal(t, "test.missing", tr.For("ko")("test.missing"))
	assert.Equal(t, "test.missing", tr.For("en")("test.missing"))
}

func TestForFormatsArguments(t *testing.T) {
	tr := newTestTranslator(t)
	assert.Equal(t, "Hello @alice, you have 3 badges", tr.For("en")("test.greet", "alice", 3))
	assert.Equal(t, "@alice님, 뱃지가 3개 있습니다", tr.For("ko")("test.greet", "alice", 3))
}

func TestNewFromFSFailsOnInvalidCatalog(t *testing.T) {
	fsys := testFS()
	fsys["ko.json"] = &fstest.MapFile{Data: []byte(`[{"id": "test.hello", `)}
	_, err := newFromFS(fsys)
	assert.Error(t, err)
}

func TestNewFromFSFailsOnMissingCatalog(t *testing.T) {
	fsys := testFS()
	delete(fsys, "ko.json")
	_, err := newFromFS(fsys)
	assert.Error(t, err)
}

func TestNewLoadsEmbeddedCatalogs(t *testing.T) {
	tr, err := New()
	require.NoError(t, err)
	require.NotNil(t, tr)
}
