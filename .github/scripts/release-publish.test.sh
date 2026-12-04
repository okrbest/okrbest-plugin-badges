#!/usr/bin/env bash
# Tests for release-publish.sh with a fake gh that keeps release state in files.
set -uo pipefail

SCRIPT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/release-publish.sh"
ROOT="$(mktemp -d)"
trap 'rm -rf "$ROOT"' EXIT

mkdir -p "$ROOT/bin"
# Fake gh. State: $STATE/drafts (one draft id per line), $STATE/calls (every call).
# FAKE_TAG_SHA: commit the remote tag points at. FAKE_ASSETS: asset names of a new draft.
# FAKE_EXTRA_DRAFT_ON_CREATE=1: another draft for the tag appears during create.
# FAKE_LIST_ERROR=1: listing releases fails.
cat >"$ROOT/bin/gh" <<'EOF'
#!/usr/bin/env bash
echo "gh $*" >>"$STATE/calls"
args="$*"
case "$args" in
  "api repos/$REPO/commits/$TAG --jq .sha")
    echo "$FAKE_TAG_SHA" ;;
  "api repos/$REPO/releases --paginate --jq "*)
    [[ ${FAKE_LIST_ERROR:-} == 1 ]] && { echo 'gh: Server Error (HTTP 500)' >&2; exit 1; }
    cat "$STATE/drafts" 2>/dev/null || true ;;
  "release create $TAG "*)
    echo 42 >>"$STATE/drafts"
    [[ ${FAKE_EXTRA_DRAFT_ON_CREATE:-} == 1 ]] && echo 43 >>"$STATE/drafts"
    echo "https://github.com/$REPO/releases/tag/untagged-abc" ;;
  "api repos/$REPO/releases/42 --jq "*)
    echo "$FAKE_ASSETS" ;;
  "api -X PATCH repos/$REPO/releases/42 -F draft=false"*)
    echo '{"id":42,"draft":false}' ;;
  *)
    echo "fake gh: unexpected call: $args" >&2; exit 2 ;;
esac
EOF
chmod +x "$ROOT/bin/gh"

mkdir -p "$ROOT/files"
echo bundle >"$ROOT/files/com.okrbest.badges-0.3.0.tar.gz"
echo sum >"$ROOT/files/com.okrbest.badges-0.3.0.tar.gz.sha256"
echo notes >"$ROOT/files/notes.md"

failures=0
cases=0

# run_case NAME EXPECTED_EXIT EXPECTED_TEXT [VAR=VALUE ...]
# Defaults: no earlier draft, tag at the expected commit, both assets on the new draft.
run_case() {
  local name=$1 want_exit=$2 want_text=$3 out rc
  shift 3
  cases=$((cases + 1))
  export STATE="$ROOT/state-$cases"
  mkdir -p "$STATE"
  : >"$STATE/calls"
  out=$(
    export PATH="$ROOT/bin:$PATH" REPO=okrbest/okrbest-plugin-badges TAG=v0.3.0 \
      GITHUB_REPOSITORY=okrbest/okrbest-plugin-badges GH_TOKEN=test-token \
      FAKE_TAG_SHA=abc123 \
      FAKE_ASSETS="com.okrbest.badges-0.3.0.tar.gz com.okrbest.badges-0.3.0.tar.gz.sha256"
    for kv in "$@"; do export "${kv?}"; done
    [[ -n ${EARLIER_DRAFT:-} ]] && echo "$EARLIER_DRAFT" >"$STATE/drafts"
    bash "$SCRIPT" v0.3.0 abc123 \
      "$ROOT/files/com.okrbest.badges-0.3.0.tar.gz" \
      "$ROOT/files/com.okrbest.badges-0.3.0.tar.gz.sha256" \
      "$ROOT/files/notes.md" 2>&1
  )
  rc=$?
  if [[ $rc -ne $want_exit || $out != *"$want_text"* ]]; then
    echo "FAIL $name: exit $rc (want $want_exit), output: $out"
    failures=$((failures + 1))
    return 1
  fi
  echo "ok   $name"
}

# called PATTERN: the case's fake gh received a call matching PATTERN.
called() { grep -q -- "$1" "$STATE/calls" 2>/dev/null; }

expect() {
  local what=$1
  shift
  if ! "$@"; then
    echo "FAIL $what"
    failures=$((failures + 1))
  fi
}

run_case "publishes the new draft by id" 0 "published v0.3.0 (release 42)"
expect "create is a draft with both files and verify-tag" \
  called "release create v0.3.0 .*com.okrbest.badges-0.3.0.tar.gz .*com.okrbest.badges-0.3.0.tar.gz.sha256 --repo okrbest/okrbest-plugin-badges --verify-tag --draft"
expect "publish patches release 42" called "api -X PATCH repos/okrbest/okrbest-plugin-badges/releases/42 -F draft=false"

run_case "refuses when a draft for the tag already exists" 1 "draft release for v0.3.0 already exists" EARLIER_DRAFT=7
expect "no create after an earlier draft" bash -c "! grep -q 'release create' '$STATE/calls'"

run_case "refuses when the tag moved to another commit" 1 "tag v0.3.0 now points at def456, not abc123" FAKE_TAG_SHA=def456
expect "no create after the tag moved" bash -c "! grep -q 'release create' '$STATE/calls'"

run_case "refuses to publish a draft without both files" 1 "draft 42 has assets 'com.okrbest.badges-0.3.0.tar.gz'" \
  FAKE_ASSETS=com.okrbest.badges-0.3.0.tar.gz
expect "no publish without both files" bash -c "! grep -q 'PATCH' '$STATE/calls'"

run_case "refuses when more than one draft exists after create" 1 "expected one draft release for v0.3.0, found 2" \
  FAKE_EXTRA_DRAFT_ON_CREATE=1
expect "no publish with two drafts" bash -c "! grep -q 'PATCH' '$STATE/calls'"

run_case "fails when listing drafts fails" 1 "Server Error" FAKE_LIST_ERROR=1
expect "no create when drafts cannot be listed" bash -c "! grep -q 'release create' '$STATE/calls'"

echo "$cases cases, $failures failures"
[[ $failures -eq 0 ]]
