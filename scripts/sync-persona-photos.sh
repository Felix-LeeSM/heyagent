#!/usr/bin/env bash
set -euo pipefail
if [[ $# != 2 || ( $1 != check && $1 != sync ) || ! -d $2 ]]; then
  echo 'Usage: scripts/sync-persona-photos.sh check|sync DIRECTORY' >&2
  exit 2
fi
exec go run ./cmd/heyagent catalog "$1" "$2"
