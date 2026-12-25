---
type: Agent Guide
title: prototype Guide
description: Boundary for the self-contained single-file HTML prototype under prototype/, generated from the SvelteKit app in web/.
tags: [agent-guide, prototype]
---

# `prototype/` Guide

`prototype/index.html` is a self-contained single-file HTML build produced from
`web/` (`pnpm -C web build:prototype`, which runs `vite build --mode single`
with SvelteKit `bundleStrategy: 'inline'` and base64-inlined images). The isolated build copies only the inline HTML to `prototype/index.html` and preserves `web/build/`. It opens
directly over `file://` or HTTP and shows the letterway landing page.
The local pen pal and world previews under `web/src/routes/prototype/penpal/`
are development routes only.

- Source components live in `web/src/`; regenerate `prototype/index.html` via
  `pnpm -C web build:prototype` instead of editing `prototype/index.html` by
  hand.
- Keep `prototype/` excluded from the Go binary (`web/build/`) and
  `scripts/ci/web.sh` checks.
- Do not commit screenshot dumps or temporary Playwright helper scripts into
  `prototype/`.
- When a UI decision becomes final, keep the behavior contract updated in
  `docs/plans/letterway.md` alongside the production components in `web/src/`.
- Follow `docs/plans/letterway/ops-and-dod.md#open-questions` before deploying Caddy.
