#!/usr/bin/env bash
# Creates the release for a tag as a draft with the bundle and its checksum, then
# publishes exactly that draft by id. Never changes an existing release.
#
# Usage: release-publish.sh <tag> <commit> <bundle> <checksum file> <notes file>
# Env:   GITHUB_REPOSITORY (owner/name), GH_TOKEN (contents: write)
set -euo pipefail

fail() {
  echo "release publish: $*" >&2
  exit 1
}

[[ $# -eq 5 ]] || fail "usage: release-publish.sh <tag> <commit> <bundle> <checksum file> <notes file>"
tag=$1 commit=$2 bundle=$3 checksum=$4 notes=$5
: "${GITHUB_REPOSITORY:?GITHUB_REPOSITORY is required}"
repo=$GITHUB_REPOSITORY

# Draft release ids for this tag, one per line. Drafts are invisible to the
# read-only guard, so they are checked here with the write token.
draft_ids() {
  gh api "repos/$repo/releases" --paginate \
    --jq ".[] | select(.draft and .tag_name == \"$tag\") | .id"
}

# 1. The tag still points at the commit that was checked and built.
tag_sha=$(gh api "repos/$repo/commits/$tag" --jq .sha)
[[ $tag_sha == "$commit" ]] || fail "tag $tag now points at $tag_sha, not $commit"

# 2. No leftover draft for this tag, so the draft published below is ours.
# Plain assignments, so a failed lookup stops the script (set -e) instead of
# reading as "no drafts".
drafts=$(draft_ids)
[[ -z $drafts ]] || fail "draft release for $tag already exists; delete it and re-run all jobs"

# 3. Create a draft with both files. gh fails if a published release for the tag exists.
gh release create "$tag" "$bundle" "$checksum" \
  --repo "$repo" \
  --verify-tag \
  --draft \
  --title "$tag" \
  --notes-file "$notes" >/dev/null

# 4. Publish that draft by id, only when it is the only one and has both files.
drafts=$(draft_ids)
mapfile -t ids <<<"$drafts"
[[ -n $drafts ]] || ids=()
[[ ${#ids[@]} -eq 1 ]] || fail "expected one draft release for $tag, found ${#ids[@]}"
id=${ids[0]}

want="$(basename "$bundle") $(basename "$checksum")"
have=$(gh api "repos/$repo/releases/$id" --jq '[.assets[].name] | sort | join(" ")')
[[ $have == "$want" ]] || fail "draft $id has assets '$have', want '$want'"

gh api -X PATCH "repos/$repo/releases/$id" -F draft=false >/dev/null
echo "published $tag (release $id)"
