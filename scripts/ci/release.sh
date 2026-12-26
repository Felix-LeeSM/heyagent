#!/usr/bin/env bash
set -euo pipefail

actionlint .github/workflows/*.yml
go test -race -tags release ./web ./cmd/heyagent
golangci-lint run --build-tags release ./web ./cmd/heyagent
python3 tests/release_test.py
