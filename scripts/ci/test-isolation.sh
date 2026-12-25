#!/usr/bin/env bash
set -euo pipefail

# Tests reach paid or shared external services only through local fakes (docs/architecture/testing.md#test-doubles).
hosts='generativelanguage\.googleapis\.com|objectstorage\.[a-z0-9-]+\.oraclecloud\.com'
if git grep --untracked -nE "$hosts" -- '*_test.go' '*.test.ts' 'tests/' ':(glob)**/testdata/**'; then
  echo "test-isolation: point tests at a local httptest fake instead of a real external API host" >&2
  exit 1
fi
