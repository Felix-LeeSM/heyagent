#!/usr/bin/env bash
set -euo pipefail

tag=${1:?expected version}
revision=${2:?expected git revision}
[[ $tag =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ && $revision =~ ^[a-f0-9]{40}$ ]] || exit 2
export DOCKER_CONFIG
DOCKER_CONFIG=$(mktemp -d)
trap 'rm -rf "$DOCKER_CONFIG"' EXIT
image=haradwaith/letterway
printf '%s' "${DOCKERHUB_TOKEN:?}" | docker login -u haradwaith --password-stdin
unset DOCKERHUB_TOKEN
docker tag "$image:sha-$revision" "$image:$tag"
docker push "$image:$tag"
digest=$(docker image inspect "$image:$tag" --format '{{json .RepoDigests}}' |
  jq -er --arg prefix "$image@" '[.[] | select(startswith($prefix))] | unique |
    if length == 1 then .[0] | split("@")[1] else error("ambiguous digest") end')
[[ $digest =~ ^sha256:[0-9a-f]{64}$ ]] || exit 1
echo "digest=$digest" >>"${GITHUB_OUTPUT:?}"
echo "Published $image:$tag ($digest) for $revision" >>"${GITHUB_STEP_SUMMARY:?}"
