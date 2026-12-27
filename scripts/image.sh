#!/usr/bin/env bash
set -euo pipefail

revision=${1:?expected git revision}
[[ $revision =~ ^[a-f0-9]{40}$ ]] || exit 2
certs=alpine:3.22@sha256:49340b346798875b5592e5d420241f2f9cfba5f47e62ebb1446a1b34734e898f
context=$(mktemp -d)
trap 'rm -rf "$context"' EXIT
docker run --rm --network none "$certs" cat /etc/ssl/certs/ca-certificates.crt >"$context/ca-certificates.crt"
test -s "$context/ca-certificates.crt"

build_image() {
  local arch=$1
  CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -trimpath -tags release,timetzdata \
    -ldflags "-s -w -X main.revision=$revision" -o "$context/heyagent" ./cmd/heyagent
  docker buildx build --platform "linux/$arch" --load --provenance=false \
    --label "org.opencontainers.image.revision=$revision" \
    -t "haradwaith/heyagent:sha-$revision-$arch" -f Dockerfile "$context"
}

case $(docker info --format '{{.Architecture}}') in
  arm64|aarch64) native=arm64 ;;
  amd64|x86_64) native=amd64 ;;
  *) echo 'unsupported Docker architecture' >&2; exit 1 ;;
esac
build_image "$native"
docker run --rm --network none --read-only "haradwaith/heyagent:sha-$revision-$native" --check-runtime
if [[ $native != arm64 ]]; then
  build_image arm64
fi
docker tag "haradwaith/heyagent:sha-$revision-arm64" "haradwaith/heyagent:sha-$revision"

while IFS= read -r ref; do
  case "$ref" in
    "haradwaith/heyagent:sha-$revision" | \
    "haradwaith/heyagent:sha-$revision-arm64" | \
    "haradwaith/heyagent:sha-$revision-$native")
      ;;
    haradwaith/heyagent:sha-*)
      docker image rm "$ref" >/dev/null 2>&1 || true
      ;;
  esac
done < <(docker images --format '{{.Repository}}:{{.Tag}}' haradwaith/heyagent)

keep_alpine=$(docker image inspect --format '{{.Id}}' "$certs" 2>/dev/null || true)
if [[ -n "$keep_alpine" ]]; then
  while IFS= read -r id; do
    if [[ -n "$id" && "$id" != "$keep_alpine" ]]; then
      docker image rm "$id" >/dev/null 2>&1 || true
    fi
  done < <(docker images --no-trunc --format '{{.ID}}' alpine)
fi
