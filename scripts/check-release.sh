#!/usr/bin/env bash
set -euo pipefail

tag=${1:?expected version}
[[ $tag =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]] || exit 2
repo="repos/${GITHUB_REPOSITORY:?}"
object=$(gh api "$repo/git/ref/tags/$tag")
ref=$(jq -er '.object.sha' <<<"$object")
if [[ $(jq -er '.object.type' <<<"$object") == tag ]]; then
  ref=$(gh api "$repo/git/tags/$ref" --jq '.object.sha')
fi
[[ $ref == "${GITHUB_SHA:?}" ]] || exit 1
[[ $(gh api "$repo/git/ref/heads/main" --jq '.object.sha') == "$GITHUB_SHA" ]] || exit 1
