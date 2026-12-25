#!/usr/bin/env bash
set -euo pipefail

revision=${1:?expected git revision}
[[ $revision =~ ^[a-f0-9]{40}$ ]] || exit 2
caddy=$(APP_IMAGE="haradwaith/letterway:sha-$revision" docker compose --env-file /dev/null \
  -f compose.yaml config --format json | jq -er '.services.caddy.image')
docker run --rm --network none -v "$PWD/Caddyfile:/etc/caddy/Caddyfile:ro" \
  "$caddy" caddy validate --config /etc/caddy/Caddyfile

context=$(mktemp -d)
trap 'rm -rf "$context"' EXIT
docker run --rm --network none "$caddy" cat /etc/ssl/certs/ca-certificates.crt >"$context/ca-certificates.crt"
test -s "$context/ca-certificates.crt"

build_image() {
  local arch=$1
  CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -trimpath -tags release,timetzdata \
    -ldflags "-s -w -X main.revision=$revision" -o "$context/letterway" ./cmd/letterway
  docker buildx build --platform "linux/$arch" --load --provenance=false \
    --label "org.opencontainers.image.revision=$revision" \
    -t "haradwaith/letterway:sha-$revision-$arch" -f Dockerfile "$context"
}

case $(docker info --format '{{.Architecture}}') in
  arm64|aarch64) native=arm64 ;;
  amd64|x86_64) native=amd64 ;;
  *) echo 'unsupported Docker architecture' >&2; exit 1 ;;
esac
build_image "$native"
docker run --rm --network none --read-only "haradwaith/letterway:sha-$revision-$native" --check-runtime
if [[ $native != arm64 ]]; then
  build_image arm64
fi
docker tag "haradwaith/letterway:sha-$revision-arm64" "haradwaith/letterway:sha-$revision"
