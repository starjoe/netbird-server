#!/usr/bin/env bash
set -euo pipefail

manifest=$1 build=$2
site="$GITHUB_SERVER_URL/$GITHUB_REPOSITORY"
if [[ $UPSTREAM_REPOSITORY == netbirdio/dashboard ]]; then
  services=(dashboard)
else
  services=(server events)
fi
for service in "${services[@]}"; do
  image="netstar-$service:$build"
  digest=$(awk -v image="$image" '$1 == image {print $2}' "$manifest")
  [[ $digest =~ ^sha256:[a-f0-9]{64}$ ]]
  printf -- '- [%s](%s/actions/runs/%s/attempts/%s) · `%s`\n' "$image" "$site" "$GITHUB_RUN_ID" "${build##*.}" "$digest"
done
