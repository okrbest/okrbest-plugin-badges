#!/usr/bin/env bash
# Checks that a pushed tag may become a release. Run from a checkout of the tag
# commit that also has origin/master (fetch-depth: 0).
#
# Usage: release-guard.sh <tag>
# Env:   GITHUB_REPOSITORY (owner/name), GH_TOKEN (read access is enough)
set -euo pipefail

fail() {
  echo "release guard: $*" >&2
  exit 1
}

[[ $# -eq 1 ]] || fail "usage: release-guard.sh <tag>"
tag=$1
: "${GITHUB_REPOSITORY:?GITHUB_REPOSITORY is required}"

# 1. Tag format: vMAJOR.MINOR.PATCH only.
[[ $tag =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]] ||
  fail "invalid tag format '$tag' (want vMAJOR.MINOR.PATCH)"
tag_version=${tag#v}

# 2. Tag version equals the plugin version at the tag commit.
plugin_version=$(node -p 'require("./plugin.json").version')
[[ $tag_version == "$plugin_version" ]] ||
  fail "tag version $tag_version does not match plugin.json version $plugin_version"

# 3. The tag commit is already on master.
commit=$(git rev-parse HEAD)
git merge-base --is-ancestor "$commit" origin/master ||
  fail "tag commit $commit is not on origin/master"

# 4. No release exists for this tag yet. Only a 404 means "none"; any other
# error stops the release because the check could not be made.
if lookup=$(gh api "repos/$GITHUB_REPOSITORY/releases/tags/$tag" 2>&1); then
  fail "release $tag already exists"
elif [[ $lookup != *"HTTP 404"* ]]; then
  fail "cannot check release $tag: $lookup"
fi

echo "release guard passed for $tag ($commit)"
