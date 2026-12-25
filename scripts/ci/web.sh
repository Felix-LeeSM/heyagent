#!/usr/bin/env bash
set -euo pipefail

cd web
pnpm install --frozen-lockfile
pnpm check
pnpm lint
pnpm test
pnpm build
