#!/usr/bin/env bash
set -euo pipefail

HEYAGENT_PREVIEW_DIR=web/build python3 -B tests/browser_layout_test.py
