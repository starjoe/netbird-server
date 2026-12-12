#!/usr/bin/env bash
# Called by the default branch after the upstream comparison succeeds.
set -euo pipefail

mode=$1 tag=$2 upstream=$3 revision=$4
[[ $mode == draft || $mode == publish ]]
[[ $tag =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ && $upstream =~ ^[0-9a-f]{40}$ && $revision =~ ^[0-9a-f]{40}$ ]]
api="repos/$GITHUB_REPOSITORY"
site="$GITHUB_SERVER_URL/$GITHUB_REPOSITORY"
marker="<!-- selfhost-release $UPSTREAM_REPOSITORY $upstream -->"

# Listing releases with the repository token includes unpublished drafts.
existing=$(gh api --paginate "$api/releases?per_page=100" \
  --jq ".[] | select(.tag_name == \"$tag\") | [.id, .draft, .target_commitish, (.body // \"\" | contains(\"$marker\"))] | @tsv")
if [[ -n $existing ]]; then
  [[ $existing != *$'\n'* ]] || { echo "::error::Multiple releases use $tag."; exit 1; }
  read -r id draft target managed <<< "$existing"
  if [[ $draft == false || $mode == draft || $managed != true ]]; then
    echo "Keeping the existing release for $tag."
    exit 0
  fi
  # A staged release stays pinned if the branch has gained more commits.
  [[ $target =~ ^[0-9a-f]{40}$ ]]
  included=$(gh api "$api/compare/$target...$revision" --jq .status)
  [[ $included == identical || $included == ahead ]]
  revision=$target
fi

# The named upstream tag must be in the fork's history with downstream changes.
[[ $(gh api "$api/compare/$upstream...$revision" --jq .status) == ahead ]]
tag_ref=$(gh api "$api/git/matching-refs/tags/$tag" \
  --jq ".[] | select(.ref == \"refs/tags/$tag\") | .ref")
if [[ -n $tag_ref ]]; then
  tagged=$(gh api "$api/commits/$tag_ref" --jq .sha)
  if [[ $tagged != "$revision" ]]; then
    echo "::error::Tag $tag already points to $tagged. Expected fork commit $revision."
    exit 1
  fi
elif [[ $mode == publish ]]; then
  # Reserve the ref atomically so a concurrent tag cannot change the source.
  gh api --method POST "$api/git/refs" -f ref="refs/tags/$tag" -f sha="$revision" --silent
fi

if [[ -n $existing ]]; then
  gh api --method PATCH "$api/releases/$id" -F draft=false --silent
  exit 0
fi

notes=$(mktemp)
trap 'rm -f "$notes"' EXIT
cat > "$notes" <<EOF
This self-hosted event edition is independently maintained by $GITHUB_REPOSITORY_OWNER. It tracks the upstream stable version $tag.

- [Upstream release]($GITHUB_SERVER_URL/$UPSTREAM_REPOSITORY/releases/tag/$tag) at \`$upstream\`
- [Fork source and build instructions]($site/tree/$revision) at \`$revision\`
- [Download the fork source]($site/archive/$revision.tar.gz) · [Dated changes from upstream]($site/compare/$upstream...$revision)
- [Management and event service license]($site/blob/$revision/management/LICENSE) · [Combined server license]($site/blob/$revision/combined/LICENSE) · [Repository license and notices]($site/blob/$revision/LICENSE)

$marker
EOF
args=(--repo "$GITHUB_REPOSITORY" --target "$revision" --title "$tag · $GITHUB_REPOSITORY_OWNER self-hosted edition" --notes-file "$notes")
if [[ $mode == draft ]]; then args+=(--draft); else args+=(--verify-tag); fi
gh release create "$tag" "${args[@]}"
