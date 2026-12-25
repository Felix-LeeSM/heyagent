#!/usr/bin/env bash
set -euo pipefail

actionlint .github/workflows/*.yml
export APP_IMAGE
APP_IMAGE="haradwaith/letterway@sha256:$(printf '%064d' 0)"
docker compose --env-file /dev/null -f compose.yaml config --format json |
  jq -e '([.services | to_entries[] | .key as $name | .value.ports[]? |
    [$name, .published, .target, .protocol]] | sort) ==
    [["caddy","443",443,"tcp"],["caddy","80",80,"tcp"]] and
    all(.services[]; .network_mode != "host" and .privileged != true)' >/dev/null
go test -race -tags release ./web ./cmd/letterway
golangci-lint run --build-tags release ./web ./cmd/letterway
python3 tests/release_test.py
