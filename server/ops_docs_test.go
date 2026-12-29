package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// The operations document is tied to the code: a migration or a log line it names must be
// there, and a migration or a kind the code has must be in it (specs/033-operations FR-003,
// FR-008).

const opsDocPath = "../spec-docs/operations.md"

func readOpsDoc(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(opsDocPath)
	require.NoError(t, err)
	return string(b)
}

// section returns the part of the document under a heading, up to the next heading of the same
// or a higher level.
func section(t *testing.T, doc, heading string) string {
	t.Helper()
	start := strings.Index(doc, "\n"+heading+"\n")
	require.GreaterOrEqual(t, start, 0, heading)
	rest := doc[start+len(heading)+2:]
	level := strings.Repeat("#", strings.Index(heading, " "))
	end := regexp.MustCompile(fmt.Sprintf(`(?m)^#{1,%d} `, len(level))).FindStringIndex(rest)
	if end != nil {
		rest = rest[:end[0]]
	}
	return rest
}

// firstCells are the code-quoted names in the first column of the table rows of a section.
func firstCells(text string) []string {
	var cells []string
	for _, line := range strings.Split(text, "\n") {
		if !strings.HasPrefix(line, "| `") {
			continue
		}
		first := strings.SplitN(line, "|", 3)[1]
		for _, m := range regexp.MustCompile("`([^`]+)`").FindAllStringSubmatch(first, -1) {
			cells = append(cells, m[1])
		}
	}
	return cells
}

func TestOperationsDocListsEveryMigrationInOrder(t *testing.T) {
	files, err := filepath.Glob("sqlstore/migrations/*.up.sql")
	require.NoError(t, err)
	var want []string
	for _, f := range files {
		want = append(want, strings.TrimSuffix(filepath.Base(f), ".up.sql"))
	}
	sort.Strings(want)
	require.NotEmpty(t, want)

	got := firstCells(section(t, readOpsDoc(t), "### 마이그레이션마다"))
	require.Equal(t, want, got)

	// Each has its down file, which the document tells the operator to run.
	for _, name := range want {
		_, err := os.Stat("sqlstore/migrations/" + name + ".down.sql")
		require.NoError(t, err, name)
	}
}

func TestOperationsDocListsEveryScheduledKind(t *testing.T) {
	var want []string
	for _, job := range notificationJobs {
		want = append(want, job.Kind)
	}
	sort.Strings(want)

	text := section(t, readOpsDoc(t), "## 4. 정기 작업")
	kinds, _, found := strings.Cut(text, "### 로그")
	require.True(t, found)
	got := firstCells(kinds)
	sort.Strings(got)
	require.Equal(t, want, got)
}

// serverLogMessages are the messages the plugin's own code logs, read from the source.
func serverLogMessages(t *testing.T) map[string]bool {
	t.Helper()
	files, err := filepath.Glob("*.go")
	require.NoError(t, err)
	re := regexp.MustCompile(`Log(?:\.)?(?:Error|Warn|Info)\("([^"]+)"`)
	found := map[string]bool{}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, err := os.ReadFile(filepath.Clean(f))
		require.NoError(t, err)
		for _, m := range re.FindAllStringSubmatch(string(b), -1) {
			found[m[1]] = true
		}
	}
	return found
}

func TestOperationsDocQuotesLogLinesTheCodeWrites(t *testing.T) {
	logged := serverLogMessages(t)
	text := section(t, readOpsDoc(t), "### 로그")

	var quoted []string
	for _, line := range strings.Split(text, "\n") {
		cells := strings.Split(line, "|")
		if len(cells) < 4 || !strings.Contains(cells[2], "`") {
			continue
		}
		for _, m := range regexp.MustCompile("`([^`]+)`").FindAllStringSubmatch(cells[2], -1) {
			quoted = append(quoted, m[1])
		}
	}
	require.GreaterOrEqual(t, len(quoted), 12)
	for _, message := range quoted {
		require.True(t, logged[message], "the document quotes a log line the code does not write: %q", message)
	}

	// The lines of the scheduled cycle are all in the document.
	for _, must := range []string{
		"Scheduled notification cycle finished",
		"Failed to schedule notifications; scheduled notifications are off until the next activation",
		"Scheduled notification job failed; the next cycle tries again",
		"Scheduled notification job panicked",
		"Skipped scheduled notifications for a team",
		"Failed to list teams for scheduled notifications",
		"Point balances do not match the ledger",
	} {
		require.True(t, logged[must], must)
		require.Contains(t, quoted, must)
	}
}

func TestOperationsDocQuotesActivationErrorsThePluginReturns(t *testing.T) {
	b, err := os.ReadFile("plugin.go")
	require.NoError(t, err)
	text := section(t, readOpsDoc(t), "### 플러그인이 켜지지 않는다")
	for _, phrase := range []string{"failed to run migrations", "failed creating the SQL store", "failed to ensure badges bot", "invalid scheduled notification kinds"} {
		require.Contains(t, string(b), phrase)
		require.Contains(t, text, phrase)
	}
}

func TestOperationsDocShowsTheStatusAsTheCodeAnswers(t *testing.T) {
	doc := readOpsDoc(t)
	for _, key := range []string{`"version"`, `"applied"`, `"latest"`, `"expected"`, `"expected_latest"`, `"current"`, `"kind"`, `"last_finished_at"`, `"recent"`, `"scheduled"`, `"last_cycle_at"`, `"last_cycle_ms"`, `"last_ran"`, `"last_failed"`} {
		require.Contains(t, doc, key)
	}
	require.Contains(t, doc, "/plugins/"+manifest.Id+"/api/v1/ops/status")
}

// A reference like 6절 "되돌리기" must point at a heading that is in that section.
func TestOperationsDocSectionReferencesPointAtTheirSections(t *testing.T) {
	doc := readOpsDoc(t)
	sections := map[string]string{}
	for _, m := range regexp.MustCompile(`(?m)^## (\d)\. (.+)$`).FindAllStringSubmatch(doc, -1) {
		sections[m[1]] = section(t, doc, "## "+m[1]+". "+m[2])
		sections[m[1]+" title"] = m[2]
	}
	refs := regexp.MustCompile(`(\d)절 "([^"]+)"`).FindAllStringSubmatch(doc, -1)
	require.GreaterOrEqual(t, len(refs), 8)
	for _, ref := range refs {
		body, ok := sections[ref[1]]
		require.True(t, ok, ref[0])
		inSection := sections[ref[1]+" title"] == ref[2] || strings.Contains(body, "\n### "+ref[2]+"\n")
		require.True(t, inSection, "%s is not a heading of section %s", ref[0], ref[1])
	}
	// No bare "N절" left to go stale without a title to check it by.
	require.Empty(t, regexp.MustCompile(`\d절[^ "]`).FindAllString(doc, -1))
}

// The migration tool's lock table is shared with the host: the document never tells the
// operator to delete it.
func TestOperationsDocKeepsTheSharedLockTable(t *testing.T) {
	doc := readOpsDoc(t)
	for _, line := range strings.Split(doc, "\n") {
		if strings.Contains(line, "db_lock") {
			require.Regexp(t, `건드리지 않는다|지우지 않는다`, line)
		}
	}
}

// What a down does besides dropping tables is said in its row: the rows of the downs that
// touch the point ledger or the audit log say so.
func TestOperationsDocSaysWhenADownTouchesTheLedgerOrTheAudit(t *testing.T) {
	text := section(t, readOpsDoc(t), "### 마이그레이션마다")
	rows := map[string]string{}
	for _, line := range strings.Split(text, "\n") {
		if m := regexp.MustCompile("^\\| `([0-9]{6}_[a-z_]+)`").FindStringSubmatch(line); m != nil {
			rows[m[1]] = line
		}
	}
	files, err := filepath.Glob("sqlstore/migrations/*.down.sql")
	require.NoError(t, err)
	checked := 0
	for _, f := range files {
		name := strings.TrimSuffix(filepath.Base(f), ".down.sql")
		b, err := os.ReadFile(filepath.Clean(f))
		require.NoError(t, err)
		sql := string(b)
		if strings.Contains(sql, "DELETE FROM rr_point_ledger") {
			require.Contains(t, rows[name], "장부", name)
			checked++
		}
		if strings.Contains(sql, "DELETE FROM rr_audit_log") {
			require.Contains(t, rows[name], "감사", name)
			checked++
		}
	}
	require.GreaterOrEqual(t, checked, 6)
}
