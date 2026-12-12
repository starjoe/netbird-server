#!/usr/bin/env bash
# Publish only the bundle built from the protected branch in this run.
set -euo pipefail

api="repos/$GITHUB_REPOSITORY"
site="$GITHUB_SERVER_URL/$GITHUB_REPOSITORY"
revision=$(git rev-parse HEAD)
[[ $revision == "$BUILD_REVISION" ]]
[[ $BUILD_TAG =~ ^(v[0-9]+\.[0-9]+\.[0-9]+)-r([0-9]+)\.[0-9]+$ ]]
tag=${BASH_REMATCH[1]}
[[ ${BASH_REMATCH[2]} == "$GITHUB_RUN_ID" ]]

# All subsequent builds of the same upstream version stay in Actions.
existing=$(gh api --paginate "$api/releases?per_page=100" \
  --jq ".[] | select(.tag_name == \"$tag\") | [.id,.draft] | @tsv")
if [[ -n $existing ]]; then
  [[ $existing != *$'\n'* ]] || { echo "::error::Multiple releases use $tag."; exit 1; }
  read -r id draft <<< "$existing"
  if [[ $draft == false ]]; then
    echo "$tag is already published. Keeping its tag, notes and assets."
    exit 0
  fi
fi

latest=$(gh api "repos/$UPSTREAM_REPOSITORY/releases/latest" --jq .tag_name)
if [[ $tag != "$latest" ]]; then
  echo "The latest upstream release is $latest. Skipping $tag."
  exit 0
fi
upstream=$(gh api "repos/$UPSTREAM_REPOSITORY/commits/$tag" --jq .sha)
[[ $upstream =~ ^[0-9a-f]{40}$ && $revision != "$upstream" ]]
[[ $(gh api "$api/compare/$upstream...$revision" --jq .status) == ahead ]]
marker="<!-- selfhost-release $UPSTREAM_REPOSITORY $upstream -->"
if [[ -n $existing ]]; then
  body=$(gh api "$api/releases/$id" --jq '.body // ""')
  [[ $body == *"$marker"* ]] || { echo "::error::Unmanaged draft for $tag."; exit 1; }
fi

bundle="$RUNNER_TEMP/release"
gh run download "$GITHUB_RUN_ID" --repo "$GITHUB_REPOSITORY" --name "$ARTIFACT" --dir "$bundle"
files=("$ARCHIVE" source.tar.gz BUILD.txt NETSTAR-NOTICE.md SHA256SUMS)
(
  cd "$bundle"
  sha256sum -c SHA256SUMS
  [[ $(git get-tar-commit-id < <(gzip -dc source.tar.gz)) == "$revision" ]]
  grep -Fxq "NetStar $BUILD_TAG" BUILD.txt
  grep -Fxq "Upstream $UPSTREAM_REPOSITORY $tag $upstream" BUILD.txt
  grep -Fxq "Source $site/tree/$revision" BUILD.txt
)
images=$(bash .github/scripts/netstar-images.sh "$bundle/BUILD.txt" "$BUILD_TAG")
notes="$RUNNER_TEMP/release-notes.md"
cat > "$notes" <<EOF
NetStar Server and Events are independently maintained by $GITHUB_REPOSITORY_OWNER, based on NetBird $tag. This release pairs the management server with a separate service for traffic records and HTTPS delivery of traffic and audit events.

基于 NetBird $tag 的独立维护版。支持新设备审批、七天流量记录与审计及流量事件推送。Server 和 Events 请使用本次构建的配套镜像。

- [中文使用说明]($site/blob/$revision/README.zh-CN.md) · [Installation and upgrade]($site/blob/$revision/README.md)
- [Upstream $tag]($GITHUB_SERVER_URL/$UPSTREAM_REPOSITORY/releases/tag/$tag) · \`$upstream\`
- [NetStar source]($site/tree/$revision) · \`$revision\` · [Changes from upstream]($site/compare/$upstream...$revision)
- [Management and Events AGPLv3]($site/blob/$revision/management/LICENSE) · [Combined AGPLv3]($site/blob/$revision/combined/LICENSE) · [BSD-3-Clause]($site/blob/$revision/LICENSE) · [Copyright and modification notices]($site/blob/$revision/NETSTAR-NOTICE.md)

### Linux amd64

Download the five attached files into one directory. Run \`sha256sum -c SHA256SUMS\` before \`docker load -i $ARCHIVE\`. The matching source and build scripts are in \`source.tar.gz\`.

将下方五个附件放在同一目录，先校验再导入镜像。构建记录与镜像摘要见 \`BUILD.txt\`，对应源码和构建脚本见 \`source.tar.gz\`。

<!-- netstar-images -->
$images
<!-- /netstar-images -->

$marker
EOF

# Stage all assets on a managed draft. A failed upload can safely be retried.
[[ $(gh api "$api/git/ref/heads/selfhost-traffic" --jq .object.sha) == "$revision" ]]
fields=(-f tag_name="$tag" -f target_commitish="$revision" -f name="$tag · NetStar Server & Events"
  -F draft=true -F prerelease=false -F body="@$notes")
if [[ -z $existing ]]; then
  id=$(gh api --method POST "$api/releases" "${fields[@]}" --jq .id)
else
  gh api --method PATCH "$api/releases/$id" "${fields[@]}" --silent
fi
(
  cd "$bundle"
  gh release upload "$tag" "${files[@]}" --clobber --repo "$GITHUB_REPOSITORY"
  assets=$(gh api "$api/releases/$id" --jq '.assets[] | [.name, .digest] | @tsv')
  for file in "${files[@]}"; do
    digest=$(sha256sum "$file")
    grep -Fxq "$file"$'\t'"sha256:${digest%% *}" <<< "$assets"
  done
)

# Reserve the release ref atomically. Never move an existing tag.
ref="refs/tags/$tag"
if [[ -z $(gh api "$api/git/matching-refs/tags/$tag" --jq ".[] | select(.ref == \"$ref\") | .ref") ]]; then
  gh api --method POST "$api/git/refs" -f ref="$ref" -f sha="$revision" --silent
fi
[[ $(gh api "$api/commits/$ref" --jq .sha) == "$revision" ]]
gh api --method PATCH "$api/releases/$id" -f tag_name="$tag" -f target_commitish="$revision" \
  -F draft=false -F prerelease=false -f make_latest=true --jq .html_url
