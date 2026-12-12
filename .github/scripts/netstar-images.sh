#!/usr/bin/env bash
set -euo pipefail

tag=$1 revision=$2
[[ $tag =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ && $revision =~ ^[0-9a-f]{40}$ ]]
api="repos/$GITHUB_REPOSITORY"
site="$GITHUB_SERVER_URL/$GITHUB_REPOSITORY"
artifact=$(gh api "$api/actions/artifacts?name=netstar-manifest-$revision" \
  --jq '[.artifacts[] | select(.expired == false and .size_in_bytes < 8192 and .workflow_run.head_branch == "selfhost-traffic" and .workflow_run.repository_id == .workflow_run.head_repository_id)] | max_by(.id) | select(.) | [.id, .workflow_run.id] | @tsv')
[[ -n $artifact ]] || exit 0
read -r id run <<< "$artifact"
[[ $id =~ ^[0-9]+$ && $run =~ ^[0-9]+$ ]]
workflow=$(gh api "$api/actions/runs/$run" --jq 'select(.conclusion == "success") | .path')
[[ $workflow == .github/workflows/selfhost-build.yml || $workflow == .github/workflows/selfhost-upstream.yml ]] || exit 0
archive=$(mktemp)
trap 'rm -f "$archive"' EXIT
gh api "$api/actions/artifacts/$id/zip" > "$archive"
manifest=$(unzip -p "$archive" BUILD.txt)
grep -Fxq "Source $site/tree/$revision" <<< "$manifest"
read -r project build <<< "$manifest"
[[ $project == NetStar && $build == "$tag-r$run."* && ${build##*.} =~ ^[0-9]+$ ]]
[[ $build == "$tag-r$run.${build##*.}" ]]
if [[ $UPSTREAM_REPOSITORY == netbirdio/dashboard ]]; then
  services=(dashboard)
else
  services=(server events)
fi
for service in "${services[@]}"; do
  image="netstar-$service:$build"
  digest=$(awk -v image="$image" '$1 == image {print $2}' <<< "$manifest")
  [[ $digest =~ ^sha256:[a-f0-9]{64}$ ]]
  printf -- '- [%s](%s/actions/runs/%s/attempts/%s) · `%s`\n' "$image" "$site" "$run" "${build##*.}" "$digest"
done
