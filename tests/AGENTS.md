---
type: Agent Guide
title: tests Guide
description: Cross-component and Playwright browser verification scripts for layout wrapping, 320px/150% sizing, and single-file prototype checks.
tags: [agent-guide, tests, browser]
---

# `tests/` Guide

Cross-component and browser verification scripts live here (`AGENTS.md#directory-structure-principles`). Component-local unit
tests stay beside the components under `web/src/`.

- `python3 tests/release_test.py` exercises release tag and live main validation against isolated command fixtures.
- `tests/browser_layout_test.py`: serves `web/build` on a free loopback port (or uses `HEYAGENT_PREVIEW_URL`, or serves the `HEYAGENT_PREVIEW_DIR`
  build copy), launches headless Chromium via Playwright, and asserts:
  - every same-origin CSS, JS, and image request on page load succeeds
    (`open_app` in `tests/browser_layout_test.py`), so a failed load is
    reported as `asset load failed` instead of a misleading layout failure;
  - 200-character unbroken user text keeps
    `document.documentElement.scrollWidth <= window.innerWidth` at `360px`+
    on the landing page;
  - the heyagent heading and AI disclosure render at 320px with 150% text
    and at 360px, both over HTTP and from `prototype/index.html` via `file://`.
- Run locally after UI changes: `pnpm -C web build && pnpm -C web build:prototype && HEYAGENT_PREVIEW_DIR=web/build python3 tests/browser_layout_test.py`.
- When another session may rebuild `web/build`, copy the
  build and pass the copy: `cp -R web/build /tmp/heyagent-snap &&
  HEYAGENT_PREVIEW_DIR=/tmp/heyagent-snap python3 tests/browser_layout_test.py`. Use
  `HEYAGENT_PREVIEW_DIR` rather than serving the copy yourself with
  `python3 -m http.server`: its listen queue of 5 resets connections when
  several browsers load at once, and pages then render without CSS.
- Keep Playwright browser binaries optional in CI (`scripts/ci/all.sh`) until a
  dedicated browser CI job is added; do not commit screenshot artifacts here.

- `scripts/ci/passkey-smoke.sh` starts a temporary PostgreSQL 17 database and loopback app for `tests/passkey_smoke.py`. Run after the web build with Playwright Chromium installed and localhost ports 8080 and 5173 free. Use only synthetic identities.
- `tests/mail_dialogs.py` runs inside `scripts/ci/passkey-smoke.sh` against the local build and synthetic browser responses. Verify thumbnail expansion, note focus return, read receipts and draft preservation on send failure at both mobile viewport sizes.
