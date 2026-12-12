#!/usr/bin/env bash
# Called by the default branch after the upstream comparison succeeds.
set -euo pipefail

mode=$1 tag=$2 upstream=$3 revision=$4
[[ $mode == draft || $mode == publish ]]
[[ $tag =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ && $upstream =~ ^[0-9a-f]{40}$ && $revision =~ ^[0-9a-f]{40}$ ]]
api="repos/$GITHUB_REPOSITORY"
site="$GITHUB_SERVER_URL/$GITHUB_REPOSITORY"
marker="<!-- selfhost-release $UPSTREAM_REPOSITORY $upstream -->"
begin="<!-- netstar-images -->"
end="<!-- /netstar-images -->"

# A scheduled check can run before the matching image build has finished.
refresh_images() {
  local body images current
  body=$(gh api "$api/releases/$id" --jq '.body // ""')
  [[ $body == *"$marker"* && $body == *"$begin"*"$end"* ]] || return 0
  images=$(bash .github/scripts/netstar-images.sh "$tag" "$target") || return 0
  [[ -n $images ]] || return 0
  current=${body#*"$begin"}
  current=${current%%"$end"*}
  [[ $current != $'\n'"$images"$'\n' ]] || return 0
  # GitHub can reset a draft to an untagged placeholder on a body-only edit.
  gh api --method PATCH "$api/releases/$id" --silent -f tag_name="$tag" \
    -f body="${body%%"$begin"*}$begin"$'\n'"$images"$'\n'"$end${body#*"$end"}"
}

# Listing releases with the repository token includes unpublished drafts.
existing=$(gh api --paginate "$api/releases?per_page=100" \
  --jq ".[] | select(.tag_name == \"$tag\") | [.id, .draft, .target_commitish, (.body // \"\" | contains(\"$marker\"))] | @tsv")
if [[ -n $existing ]]; then
  [[ $existing != *$'\n'* ]] || { echo "::error::Multiple releases use $tag."; exit 1; }
  read -r id draft target managed <<< "$existing"
  [[ $managed == true ]] || exit 0
  if [[ $draft == false || $mode == draft ]]; then
    if [[ $target =~ ^[0-9a-f]{40}$ ]]; then refresh_images; fi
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
  refresh_images
  gh api --method PATCH "$api/releases/$id" -f tag_name="$tag" -F draft=false --silent
  exit 0
fi

notes=$(mktemp)
trap 'rm -f "$notes"' EXIT
images=$(bash .github/scripts/netstar-images.sh "$tag" "$revision") || images=
cat > "$notes" <<EOF
NetStar Server and Events are independently maintained by $GITHUB_REPOSITORY_OWNER and based on NetBird $tag.

- [Upstream release]($GITHUB_SERVER_URL/$UPSTREAM_REPOSITORY/releases/tag/$tag) at \`$upstream\`
- [Fork source and build instructions]($site/tree/$revision) at \`$revision\`
- [Download the fork source]($site/archive/$revision.tar.gz) · [Dated changes from upstream]($site/compare/$upstream...$revision)
- [Management and Events AGPLv3]($site/blob/$revision/management/LICENSE) · [Combined AGPLv3]($site/blob/$revision/combined/LICENSE) · [BSD-3-Clause]($site/blob/$revision/LICENSE) · [Component notices]($site/blob/$revision/NETSTAR-NOTICE.md)
- [Image builds]($site/actions/workflows/selfhost-build.yml) include the source, image digests in BUILD.txt and file checksums in SHA256SUMS.
$begin
$images
$end

$marker
EOF
args=(--repo "$GITHUB_REPOSITORY" --target "$revision" --title "$tag · NetStar Server & Events" --notes-file "$notes")
if [[ $mode == draft ]]; then args+=(--draft); else args+=(--verify-tag); fi
gh release create "$tag" "${args[@]}"
