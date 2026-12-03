#!/usr/bin/env bash
# spec-workflow v1.4.0 — upstream sync module (enabled when WORKFLOW_FORK="true")
# Per-commit upstream sync helper. See .specify/upstream-policy.md and the speckit-sync skill.
# It refreshes the mirror, lists unprocessed upstream commits oldest first, prints evaluation
# material and records exclude/spec/baseline decisions in the ledger. It never cherry-picks, resets
# the mirror, pushes, merges or opens pull requests; the person evaluating each commit decides.
# Every name comes from .specify/workflow.env.
set -euo pipefail

USAGE='Usage: upstream-sync.sh update | status | next [n] | signals <hash> | exclude <hash> <reason> | to-spec <hash> <spec> | baseline <hash> <reason>'

# Ledger section titles. They are read back by this script, so change them only together.
PENDING_TITLE='미반영 커밋'
EXCLUDED_TITLE='제외된 커밋'
SPEC_TITLE='spec 전환 커밋'
BASELINE_TITLE='기준선'

fail() {
  echo "$*" >&2
  exit 1
}
usage() {
  echo "$USAGE" >&2
  exit 2
}

[[ $# -ge 1 ]] || usage
cd "$(git rev-parse --show-toplevel)"
[[ -f .specify/workflow.env ]] || fail '.specify/workflow.env is missing; run this on a work branch, not on the mirror.'
# shellcheck source=/dev/null
source .specify/workflow.env
[[ ${WORKFLOW_FORK:-} == true ]] || fail 'WORKFLOW_FORK is not "true"; the upstream sync module is not enabled.'
for key in WORKFLOW_MAIN_BRANCH UPSTREAM_REMOTE UPSTREAM_BRANCH UPSTREAM_MIRROR UPSTREAM_COMMIT_URL \
  UPSTREAM_LEDGER UPSTREAM_PROTECTED_PATHS UPSTREAM_MIGRATION_PATHS; do
  [[ -n ${!key:-} ]] || fail "workflow.env: missing $key"
done

MAIN=$WORKFLOW_MAIN_BRANCH
MIRROR=$UPSTREAM_MIRROR
REMOTE=$UPSTREAM_REMOTE
REMOTE_REF="$UPSTREAM_REMOTE/$UPSTREAM_BRANCH"
COMMIT_URL=${UPSTREAM_COMMIT_URL%/}
LEDGER=$UPSTREAM_LEDGER
BASE="${SYNC_BASE_BRANCH:-HEAD}"
git rev-parse --verify -q "$BASE^{commit}" >/dev/null || fail "unknown base: $BASE"

# The commit URL goes into extended regular expressions, so escape its special characters.
COMMIT_URL_ERE=$(printf '%s' "$COMMIT_URL" | sed 's/[][\.*^$()+?{}|]/\\&/g')

require_mirror() {
  git show-ref --verify --quiet "refs/heads/$MIRROR" || fail "$MIRROR does not exist; run update first."
}

base_label() {
  if [[ $BASE == HEAD ]]; then
    git symbolic-ref --quiet --short HEAD || echo HEAD
  else
    echo "$BASE"
  fi
}

# Escape a value for a Markdown table cell (backslash, pipe, brackets; newlines become spaces).
md_escape() {
  local s=$1
  s=${s//\\/\\\\}
  s=${s//|/\\|}
  s=${s//\[/\\[}
  s=${s//\]/\\]}
  s=${s//$'\n'/ }
  printf '%s' "$s"
}

# Full hashes of the rows in the given ledger sections. Only the link in the second column (the
# commit title) counts, so a link written into a reason or spec cell never records a decision.
section_hashes() {
  [[ -f $LEDGER ]] || return 0
  local titles
  titles=$(printf '## %s\n' "$@")
  awk -v titles="$titles" 'BEGIN { n = split(titles, t, "\n"); for (i = 1; i <= n; i++) want[t[i]] = 1 }
    /^## / { keep = ($0 in want) } keep' "$LEDGER" |
    { grep -oE "^\| \`[0-9a-f]+\` \| \[([^]\\\\]|\\\\.)*]\($COMMIT_URL_ERE/[0-9a-f]{40}\)" || true; } |
    { grep -oE '[0-9a-f]{40}\)$' || true; } | tr -d ')'
}

# Upstream commits that count as processed: provenance in fork-only commit bodies, appendix rows,
# and every mirror commit reachable from a baseline. Fork-only commits are in <base> but not in the
# mirror, so upstream's own messages never count.
processed_hashes() {
  {
    # Replay provenance in ancestry order: a revert cancels a pick; a later pick restores it.
    git log --reverse --topo-order --format=%B "$MIRROR..$BASE" |
      { grep -oE "\(cherry picked from commit [0-9a-f]{40}|^Upstream(-Revert)?: $COMMIT_URL_ERE/[0-9a-f]{40}" || true; } |
      awk '{ hash = substr($0, length($0) - 39); if ($0 ~ /^Upstream-Revert:/) delete done[hash]; else done[hash] = 1 }
        END { for (hash in done) print hash }'
    section_hashes "$EXCLUDED_TITLE" "$SPEC_TITLE"
    local baseline
    for baseline in $(section_hashes "$BASELINE_TITLE"); do
      git rev-list "$baseline"
    done
  } | sort -u
}

# Pending upstream commits, oldest first: "<full hash>\t<YYYY-MM-DD>\t<subject>".
pending() {
  local processed
  processed=$(processed_hashes)
  git log --reverse --topo-order --date=format:%Y-%m-%d --format='%H%x09%ad%x09%s' "$BASE..$MIRROR" |
    awk -F'\t' 'NR == FNR { done[$0] = 1; next } !($1 in done)' <(printf '%s\n' "$processed") -
}

# Newest processed commit inside the pending range; else the merge base; else the newest baseline.
last_processed() {
  local processed last
  processed=$(processed_hashes)
  last=$(git log --reverse --topo-order --format=%H "$BASE..$MIRROR" |
    awk 'NR == FNR { done[$0] = 1; next } ($0 in done) { last = $0 } END { print last }' <(printf '%s\n' "$processed") -)
  [[ -n $last ]] || last=$(git merge-base "$BASE" "$MIRROR" 2>/dev/null || true)
  [[ -n $last ]] || last=$(section_hashes "$BASELINE_TITLE" | tail -n 1)
  [[ -n $last ]] || fail "no common history with $MIRROR; record a baseline first."
  echo "$last"
}

commit_link() {
  local full=$1 subject
  subject=$(git log -1 --format=%s "$full")
  printf '[%s](%s/%s)' "$(md_escape "$subject")" "$COMMIT_URL" "$full"
}

# An appendix section as stored in the ledger, or an empty table in the standard layout.
appendix_section() {
  local title=$1 column=$2
  if [[ -f $LEDGER ]] && grep -qx "## $title" "$LEDGER"; then
    awk -v t="## $title" '$0 == t { on = 1; print; next } on && /^## / { exit } on' "$LEDGER" |
      awk '{ line[NR] = $0; if ($0 != "") last = NR } END { for (i = 1; i <= last; i++) print line[i] }'
  else
    printf '## %s\n\n| 커밋 | 제목 | %s |\n|---|---|---|\n' "$title" "$column"
  fi
}

# The header names the main branch and HEAD rather than the branch it was refreshed on, and the
# upstream tip rather than a clock time, so the committed ledger stays true after a fast-forward
# landing and a repeated update without changes rewrites the same bytes.
write_ledger() {
  local target ref note tip tip_date rows count last last_date excluded spec baseline
  last=$(last_processed)
  if [[ $BASE == HEAD ]]; then
    target=$MAIN ref=HEAD note=". 작업 브랜치에서 갱신하면 그 브랜치를 \`$MAIN\`에 반영한 뒤의 목록이다"
  else
    target=$BASE ref=$BASE note=''
  fi
  tip=$(git rev-parse --verify "$MIRROR^{commit}")
  tip_date=$(git log -1 --date=format:%Y-%m-%d --format=%ad "$tip")
  # pending() already carries each subject, so no per-row git call is needed.
  rows=$(pending | while IFS=$'\t' read -r full date subject; do
    printf '| `%s` | [%s](%s/%s) | %s |\n' "${full:0:8}" "$(md_escape "$subject")" "$COMMIT_URL" "$full" "$date"
  done)
  count=0
  [[ -z $rows ]] || count=$(printf '%s\n' "$rows" | wc -l | tr -d ' ')
  last_date=$(git log -1 --date=format:%Y-%m-%d --format=%ad "$last")
  excluded=$(appendix_section "$EXCLUDED_TITLE" '사유')
  spec=$(appendix_section "$SPEC_TITLE" 'spec')
  baseline=$(appendix_section "$BASELINE_TITLE" '사유')
  mkdir -p "$(dirname "$LEDGER")"
  {
    echo "# $MIRROR 미반영 커밋 목록"
    echo
    echo "\`$target\`에 반영되지 않은 \`$MIRROR\`(원본 \`$REMOTE_REF\`) 커밋 목록이다(오래된 순)."
    echo '`speckit-sync` 스킬이 이 목록을 갱신하고 소비한다. spec-workflow v1.4.0'
    echo
    echo "- 원본 최신 커밋: \`${tip:0:8}\` $(commit_link "$tip") ($tip_date)"
    echo "- 기준: \`git log $ref..$MIRROR\`에서 처리 기록(커밋 본문의 원본 기록, 아래 부록과 기준선)을 뺀 목록$note"
    echo "- 남은 커밋: ${count}개"
    echo "- 마지막 처리 커밋: \`${last:0:8}\` $(commit_link "$last") ($last_date)"
    echo
    echo "## $PENDING_TITLE"
    echo
    echo '| 커밋 | 제목 | 날짜 |'
    echo '|---|---|---|'
    [[ -z $rows ]] || printf '%s\n' "$rows"
    echo
    printf '%s\n' "$excluded"
    echo
    printf '%s\n' "$spec"
    echo
    printf '%s\n' "$baseline"
  } >"$LEDGER"
  echo "updated: $LEDGER (pending $count)"
}

cmd_update() {
  # Git refuses branch -f for a branch checked out in any worktree, even if it is clean.
  if git worktree list --porcelain | grep -qx "branch refs/heads/$MIRROR"; then
    fail "$MIRROR is checked out in a worktree."
  fi
  git fetch "$REMOTE" >&2 || fail 'fetch failed; mirror and ledger unchanged.'
  local target
  target=$(git rev-parse --verify -q "refs/remotes/$REMOTE_REF^{commit}") || fail "$REMOTE_REF is missing after fetch."
  if git show-ref --verify --quiet "refs/heads/$MIRROR"; then
    git merge-base --is-ancestor "$MIRROR" "$target" || fail "$MIRROR diverged; inspect it manually. No reset performed."
    git branch -f "$MIRROR" "$target" >/dev/null
  else
    git branch "$MIRROR" "$target" >/dev/null
  fi
  git branch --set-upstream-to="$REMOTE_REF" "$MIRROR" >/dev/null
  write_ledger
}

count_rows() {
  appendix_section "$1" x | grep -c '^| `' || true
}

cmd_status() {
  require_mirror
  local count last
  last=$(last_processed)
  count=$(pending | wc -l | tr -d ' ')
  echo "base: $(base_label) ($(git rev-parse --short "$BASE"))"
  echo "pending: $count"
  echo "last processed: $(git log -1 --format='%h %s' "$last")"
  echo "excluded: $(count_rows "$EXCLUDED_TITLE"), spec: $(count_rows "$SPEC_TITLE"), baseline: $(count_rows "$BASELINE_TITLE")"
}

cmd_next() {
  local n=$1
  [[ $n =~ ^[1-9][0-9]*$ ]] || usage
  require_mirror
  # awk instead of head: head closing the pipe early would trip pipefail.
  pending | awk -v n="$n" 'NR <= n'
}

# Print stdin, or "(none)" when it is empty.
or_none() {
  local text
  text=$(cat)
  if [[ -n $text ]]; then printf '%s\n' "$text"; else echo '(none)'; fi
}

cmd_signals() {
  local full parents paths out rc help
  full=$(git rev-parse --verify -q "$1^{commit}") || fail "unknown commit: $1"
  require_mirror
  # `git merge-tree -h` exits 129, so read the help text instead of piping it under pipefail.
  # --merge-base (Git 2.40) is needed to predict a cherry-pick rather than a merge.
  help=$(git merge-tree -h 2>&1 || true)
  parents=$(git rev-list --parents -n 1 "$full" | awk '{ print NF - 1 }')

  echo '=== COMMIT ==='
  git log -1 --date=format:%Y-%m-%d --format='%H%n%s%n%ad' "$full"
  if [[ $parents -gt 1 ]]; then echo "parents: $parents (MERGE)"; else echo "parents: $parents"; fi

  if [[ $parents -gt 1 ]]; then
    echo '=== MERGE REVIEW (do not exclude without inspecting merge-only changes) ==='
    if [[ $parents -eq 2 ]]; then
      git -c core.quotePath=false show --remerge-diff --format= "$full" | or_none
    else
      echo 'UNAVAILABLE (more than two parents); inspect every parent diff and the resulting tree.'
    fi
  fi

  echo '=== SIZE ==='
  if [[ $parents -eq 0 ]]; then
    git show --shortstat --format= "$full" | sed '/^$/d' | or_none
    paths=$(git -c core.quotePath=false show --name-only --format= "$full" | sed '/^$/d')
  else
    git diff --shortstat "$full^1" "$full" | or_none
    paths=$(git -c core.quotePath=false diff --name-only "$full^1" "$full")
  fi

  echo '=== CONFLICT PREDICTION (cherry-pick onto HEAD) ==='
  if [[ $parents -eq 0 ]]; then
    echo 'UNAVAILABLE (root commit)'
  elif [[ $help != *merge-base* ]]; then
    echo 'UNAVAILABLE (git < 2.40)'
  else
    set +e
    out=$(git -c core.quotePath=false merge-tree --write-tree --name-only --merge-base="$full^1" HEAD "$full" 2>&1)
    rc=$?
    set -e
    case $rc in
      0) echo CLEAN ;;
      1)
        echo CONFLICT
        # After the tree id come the conflicted paths, then a blank line and informational messages.
        printf '%s\n' "$out" | awk 'NR == 1 { next } /^$/ { exit } { print }'
        ;;
      *) fail "merge-tree failed for $full: $out" ;;
    esac
  fi

  echo '=== PATHS MISSING IN HEAD ==='
  printf '%s\n' "$paths" | while IFS= read -r path; do
    [[ -z $path ]] || git cat-file -e "HEAD:$path" 2>/dev/null || echo "$path"
  done | or_none

  echo '=== PROTECTED PATHS ==='
  printf '%s\n' "$paths" | { grep -E "$UPSTREAM_PROTECTED_PATHS" || true; } | or_none

  echo '=== MIGRATIONS ==='
  printf '%s\n' "$paths" | { grep -E "$UPSTREAM_MIGRATION_PATHS" || true; } | or_none

  echo '=== FORK HISTORY (fork commits on touched paths) ==='
  local -a list=()
  while IFS= read -r path; do
    [[ -z $path ]] || list+=("$path")
  done <<<"$paths"
  if [[ ${#list[@]} -gt 0 ]]; then
    git log --oneline -n 10 "$MIRROR..HEAD" -- "${list[@]}" | or_none
  else
    echo '(none)'
  fi
}

# Decisions are recorded on a work branch only.
require_work_branch() {
  local branch
  branch=$(git symbolic-ref --quiet --short HEAD) || fail 'refusing to record on a detached HEAD.'
  if [[ $branch == "$MAIN" || $branch == "$MIRROR" ]]; then
    fail "refusing to record on $branch; use a sync/* work branch."
  fi
}

# Append a row at the end of an appendix table, creating the ledger layout first when needed.
append_row() {
  local title=$1 row=$2 content
  if [[ ! -f $LEDGER ]]; then
    mkdir -p "$(dirname "$LEDGER")"
    {
      echo "# $MIRROR 미반영 커밋 목록"
      echo
      appendix_section "$EXCLUDED_TITLE" '사유'
      echo
      appendix_section "$SPEC_TITLE" 'spec'
      echo
      appendix_section "$BASELINE_TITLE" '사유'
    } >"$LEDGER"
  elif ! grep -qx "## $title" "$LEDGER"; then
    printf '\n## %s\n\n| 커밋 | 제목 | 사유 |\n|---|---|---|\n' "$title" >>"$LEDGER"
  fi
  # Values travel through ENVIRON because awk -v would interpret the backslash escapes.
  content=$(TITLE="## $title" ROW="$row" awk '
    { line[NR] = $0 }
    END {
      title = ENVIRON["TITLE"]; row = ENVIRON["ROW"]
      for (i = 1; i <= NR; i++) if (line[i] == title) { start = i; break }
      last = start
      for (i = start + 1; i <= NR; i++) { if (line[i] ~ /^## /) break; if (line[i] ~ /^\|/) last = i }
      for (i = 1; i <= NR; i++) { print line[i]; if (i == last) print row }
    }' "$LEDGER")
  printf '%s\n' "$content" >"$LEDGER"
}

# Record an exclude or spec decision for a pending commit.
cmd_record() {
  local kind=$1 hash=$2 text=$3 full title label
  require_work_branch
  full=$(git rev-parse --verify -q "$hash^{commit}") || fail "unknown commit: $hash"
  require_mirror
  # awk reads the whole list, so no early pipe close can trip pipefail.
  pending | awk -F'\t' -v h="$full" '$1 == h { found = 1 } END { exit !found }' ||
    fail "not a pending upstream commit: $hash"
  if [[ $kind == exclude ]]; then title=$EXCLUDED_TITLE label=reason; else title=$SPEC_TITLE label=spec; fi
  [[ -n ${text//[[:space:]]/} ]] || fail "$label must not be empty."
  write_ledger >/dev/null
  append_row "$title" "| \`${full:0:8}\` | $(commit_link "$full") | $(md_escape "$text") |"
  write_ledger
}

# Record that a mirror commit and everything before it are already in the fork.
cmd_baseline() {
  local hash=$1 text=$2 full
  require_work_branch
  full=$(git rev-parse --verify -q "$hash^{commit}") || fail "unknown commit: $hash"
  require_mirror
  git merge-base --is-ancestor "$full" "$MIRROR" || fail "not a commit of $MIRROR: $hash"
  [[ -n ${text//[[:space:]]/} ]] || fail 'reason must not be empty.'
  append_row "$BASELINE_TITLE" "| \`${full:0:8}\` | $(commit_link "$full") | $(md_escape "$text") |"
  write_ledger
}

case "$1" in
  update) [[ $# -eq 1 ]] || usage; cmd_update ;;
  status) [[ $# -eq 1 ]] || usage; cmd_status ;;
  next) [[ $# -le 2 ]] || usage; cmd_next "${2:-1}" ;;
  signals) [[ $# -eq 2 ]] || usage; cmd_signals "$2" ;;
  exclude) [[ $# -eq 3 ]] || usage; cmd_record exclude "$2" "$3" ;;
  to-spec) [[ $# -eq 3 ]] || usage; cmd_record to-spec "$2" "$3" ;;
  baseline) [[ $# -eq 3 ]] || usage; cmd_baseline "$2" "$3" ;;
  *) usage ;;
esac
