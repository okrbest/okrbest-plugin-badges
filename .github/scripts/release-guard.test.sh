#!/usr/bin/env bash
# Tests for release-guard.sh. Each case builds a throwaway repository with an
# origin remote and a fake gh on PATH, so no network or real release is used.
set -uo pipefail

SCRIPT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/release-guard.sh"
ROOT="$(mktemp -d)"
trap 'rm -rf "$ROOT"' EXIT

# The hosted runner has no git identity, and the developer's settings must not leak in.
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
export GIT_AUTHOR_NAME=release-guard-test GIT_AUTHOR_EMAIL=release-guard-test@example.invalid
export GIT_COMMITTER_NAME=release-guard-test GIT_COMMITTER_EMAIL=release-guard-test@example.invalid

# Fake gh: FAKE_GH_MODE decides what the release lookup returns.
mkdir -p "$ROOT/bin"
cat >"$ROOT/bin/gh" <<'EOF'
#!/usr/bin/env bash
echo "$*" >>"$FAKE_GH_LOG"
case "${FAKE_GH_MODE:-}" in
  notfound) echo 'gh: Not Found (HTTP 404)' >&2; exit 1 ;;
  exists) echo '{"id":1,"tag_name":"x"}'; exit 0 ;;
  *) echo 'gh: Server Error (HTTP 500)' >&2; exit 1 ;;
esac
EOF
chmod +x "$ROOT/bin/gh"

# Repository: master has plugin.json version 0.3.0; branch "work" has one extra commit.
git init -q --bare "$ROOT/remote.git"
git init -q -b master "$ROOT/repo"
(
  set -e
  cd "$ROOT/repo"
  printf '{\n  "id": "com.okrbest.badges",\n  "version": "0.3.0"\n}\n' >plugin.json
  git add plugin.json && git commit -q -m base
  git remote add origin "$ROOT/remote.git"
  git push -q origin master
  git checkout -q -b work
  echo change >file && git add file && git commit -q -m work
  git checkout -q master
)

failures=0
cases=0

# run_case NAME REF TAG GH_MODE EXPECTED_EXIT EXPECTED_TEXT
run_case() {
  local name=$1 ref=$2 tag=$3 mode=$4 want_exit=$5 want_text=$6 out rc
  cases=$((cases + 1))
  : >"$ROOT/gh.log"
  git -C "$ROOT/repo" checkout -q "$ref"
  out=$(cd "$ROOT/repo" && PATH="$ROOT/bin:$PATH" FAKE_GH_MODE=$mode FAKE_GH_LOG="$ROOT/gh.log" \
    GITHUB_REPOSITORY=okrbest/okrbest-plugin-badges GH_TOKEN=test-token \
    bash "$SCRIPT" "$tag" 2>&1)
  rc=$?
  if [[ $rc -ne $want_exit || $out != *"$want_text"* ]]; then
    echo "FAIL $name: exit $rc (want $want_exit), output: $out"
    failures=$((failures + 1))
  else
    echo "ok   $name"
  fi
}

run_case "passes on master with matching version" master v0.3.0 notfound 0 "release guard passed for v0.3.0"
run_case "rejects a tag without patch number" master v0.3 notfound 1 "invalid tag format"
run_case "rejects a tag with a suffix" master 'v0.3.0;true' notfound 1 "invalid tag format"
run_case "rejects a tag that differs from plugin.json" master v0.3.1 notfound 1 "does not match plugin.json version 0.3.0"
run_case "rejects a commit that is not on origin/master" work v0.3.0 notfound 1 "is not on origin/master"
run_case "rejects an existing release" master v0.3.0 exists 1 "release v0.3.0 already exists"
run_case "fails when the release lookup errors" master v0.3.0 error 1 "cannot check release v0.3.0"

# The lookup must target this repository and tag.
run_case "looks up the tag in the given repository" master v0.3.0 notfound 0 "passed"
if ! grep -q 'repos/okrbest/okrbest-plugin-badges/releases/tags/v0.3.0' "$ROOT/gh.log"; then
  echo "FAIL gh lookup arguments: $(cat "$ROOT/gh.log")"
  failures=$((failures + 1))
fi

echo "$cases cases, $failures failures"
[[ $failures -eq 0 ]]
