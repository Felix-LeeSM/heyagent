#!/usr/bin/env bash
set -euo pipefail

pnpm -C web build:prototype
HEYAGENT_PREVIEW_DIR=web/build python3 -B tests/browser_layout_test.py
