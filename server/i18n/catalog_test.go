package i18n

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type catalogEntry struct {
	ID          string `json:"id"`
	Translation string `json:"translation"`
}

// readCatalog parses a catalog and rejects duplicate IDs.
func readCatalog(data []byte) (map[string]string, error) {
	var entries []catalogEntry
	if err := json.Unmarshal(data, &entries); err != nil {
		return nil, err
	}
	catalog := make(map[string]string, len(entries))
	for _, e := range entries {
		if _, ok := catalog[e.ID]; ok {
			return nil, fmt.Errorf("duplicate message id %q", e.ID)
		}
		catalog[e.ID] = e.Translation
	}
	return catalog, nil
}

// diffKeys reports keys present in only one of the two catalogs.
func diffKeys(a, b map[string]string) []string {
	var out []string
	for k := range a {
		if _, ok := b[k]; !ok {
			out = append(out, k)
		}
	}
	for k := range b {
		if _, ok := a[k]; !ok {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

// printfVerbs lists "argument position:verb" for each verb in a format string,
// resolving explicit indexes such as %[2]s so that word order may differ.
func printfVerbs(format string) []string {
	var verbs []string
	next := 1
	for i := 0; i < len(format); i++ {
		if format[i] != '%' {
			continue
		}
		i++
		for i < len(format) && strings.ContainsRune("+-# 0", rune(format[i])) {
			i++
		}
		arg := next
		if i < len(format) && format[i] == '[' {
			end := strings.IndexByte(format[i:], ']')
			if end > 0 {
				_, _ = fmt.Sscanf(format[i+1:i+end], "%d", &arg)
				i += end + 1
			}
		}
		for i < len(format) && (format[i] >= '0' && format[i] <= '9' || format[i] == '.') {
			i++
		}
		if i >= len(format) {
			break
		}
		if format[i] == '%' {
			continue
		}
		verbs = append(verbs, fmt.Sprintf("%d:%c", arg, format[i]))
		next = arg + 1
	}
	sort.Strings(verbs)
	return verbs
}

// verbProblems reports keys whose printf verbs differ between catalogs.
func verbProblems(en, other map[string]string) []string {
	var out []string
	for k, enText := range en {
		otherText, ok := other[k]
		if !ok {
			continue
		}
		if strings.Join(printfVerbs(enText), ",") != strings.Join(printfVerbs(otherText), ",") {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

// textProblems reports empty translations and template delimiters.
func textProblems(catalog map[string]string) []string {
	var out []string
	for k, v := range catalog {
		if strings.TrimSpace(v) == "" || strings.Contains(v, "{{") {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

// codeKeyProblems compares message key literals used in code with catalog keys.
func codeKeyProblems(codeKeys map[string]bool, catalog map[string]string) []string {
	var out []string
	for k := range codeKeys {
		if _, ok := catalog[k]; !ok {
			out = append(out, k)
		}
	}
	for k := range catalog {
		if !codeKeys[k] {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

var keyLiteral = regexp.MustCompile(`"(badges\.server\.[a-z0-9_.]+)"`)

// collectCodeKeys gathers message key literals from non-test Go files under root.
func collectCodeKeys(t *testing.T, root string) map[string]bool {
	t.Helper()
	keys := map[string]bool{}
	fsys := os.DirFS(root)
	err := fs.WalkDir(fsys, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		data, err := fs.ReadFile(fsys, path)
		if err != nil {
			return err
		}
		for _, m := range keyLiteral.FindAllStringSubmatch(string(data), -1) {
			keys[m[1]] = true
		}
		return nil
	})
	require.NoError(t, err)
	return keys
}

func loadCatalogFile(t *testing.T, name string) map[string]string {
	t.Helper()
	data, err := catalogFiles.ReadFile(name)
	require.NoError(t, err)
	catalog, err := readCatalog(data)
	require.NoError(t, err)
	return catalog
}

func TestCatalogsHaveSameKeys(t *testing.T) {
	en := loadCatalogFile(t, "en.json")
	ko := loadCatalogFile(t, "ko.json")
	assert.Empty(t, diffKeys(en, ko))
}

func TestCatalogsHaveSameVerbs(t *testing.T) {
	en := loadCatalogFile(t, "en.json")
	ko := loadCatalogFile(t, "ko.json")
	assert.Empty(t, verbProblems(en, ko))
}

func TestCatalogsHaveUsableText(t *testing.T) {
	for _, name := range catalogNames {
		assert.Empty(t, textProblems(loadCatalogFile(t, name)), name)
	}
}

func TestCodeKeysMatchCatalog(t *testing.T) {
	en := loadCatalogFile(t, "en.json")
	codeKeys := collectCodeKeys(t, "..")
	assert.Empty(t, codeKeyProblems(codeKeys, en))
}

// The checks below prove that each checker catches the defect it guards against.

func TestReadCatalogRejectsDuplicates(t *testing.T) {
	_, err := readCatalog([]byte(`[{"id": "a", "translation": "x"}, {"id": "a", "translation": "y"}]`))
	assert.Error(t, err)

	catalog, err := readCatalog([]byte(`[{"id": "a", "translation": "x"}]`))
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"a": "x"}, catalog)
}

func TestDiffKeysDetectsMissingKeys(t *testing.T) {
	en := map[string]string{"a": "A", "b": "B"}
	ko := map[string]string{"a": "가", "c": "다"}
	assert.Equal(t, []string{"b", "c"}, diffKeys(en, ko))
}

func TestVerbProblemsDetectsMismatches(t *testing.T) {
	en := map[string]string{
		"same":      "@%s granted %s",
		"reordered": "@%s granted %s",
		"missing":   "Badge %s for @%s",
		"kind":      "%d badges",
		"percent":   "100%% done %s",
	}
	ko := map[string]string{
		"same":      "@%s님이 %s 부여",
		"reordered": "%[2]s: @%[1]s님이 부여",
		"missing":   "뱃지 %s",
		"kind":      "뱃지 %s개",
		"percent":   "%s 100%% 완료",
	}
	assert.Equal(t, []string{"kind", "missing"}, verbProblems(en, ko))
}

func TestTextProblemsDetectsEmptyAndTemplates(t *testing.T) {
	catalog := map[string]string{"ok": "fine", "empty": " ", "tmpl": "Hi {{.Name}}"}
	assert.Equal(t, []string{"empty", "tmpl"}, textProblems(catalog))
}

func TestCodeKeyProblemsDetectsBothDirections(t *testing.T) {
	codeKeys := map[string]bool{"badges.server.a": true, "badges.server.missing": true}
	catalog := map[string]string{"badges.server.a": "A", "badges.server.unused": "U"}
	assert.Equal(t, []string{"badges.server.missing", "badges.server.unused"}, codeKeyProblems(codeKeys, catalog))
}

// The host refuses a dialog whose help text is longer than 150 bytes, and Korean takes three
// bytes a letter (specs/030-security-privacy).
func TestDialogHelpFitsTheHost(t *testing.T) {
	for _, name := range catalogNames {
		for id, text := range loadCatalogFile(t, name) {
			if strings.Contains(id, ".dialog.") && strings.HasSuffix(id, "_help") && !strings.Contains(text, "%") {
				assert.LessOrEqual(t, len(text), 150, "%s in %s", id, name)
			}
		}
	}
}
