---
name: pr-review
description: Use when reviewing a heyagent pull request, especially as a spawned reviewer subagent. Produces a structured, read-only review against heyagent's issue, milestone, label, privacy, cost, directory, plan, and verification rules.
---

# heyagent PR Review

Use this skill for PR review. The reviewer is read-only unless the user
explicitly asks for fixes.

## Inputs

Required context:

- repository path
- PR number or branch
- linked issue
- milestone
- changed files

Read first:

1. `AGENTS.md`
2. nearest `AGENTS.md` files for changed paths
3. `docs/architecture/agent-workflow.md`
4. `docs/plans/heyagent.md` sections for the affected surface

## Review Checks

Check these in order:

1. Scope: PR matches the linked issue and milestone.
2. Metadata: type, area, and risk labels match changed paths
   (`docs/architecture/agent-workflow.md#labels`).
3. Size: PR is small enough for accurate review, or the size exception is clear.
4. Privacy: no user names, login IDs, letters, private memories, photo keys,
   or credentials reach logs, metrics, error messages, or the repository.
5. Authorization: users see only their own threads and authorized photos.
   Admin endpoints exclude letters, private notes, memories and uploaded photos.
6. Cost: reserve budget before every paid Gemini Flex call, including world ticks.
7. Data safety: fence worker writes by lease generation and publish replies,
   notes and memory updates atomically at delivery.
8. Plan and docs: `docs/plans/heyagent.md` or the owning doc changes with
   behavior.
9. Tests: local and GitHub checks match the risk and affected areas; new rules
   have a test that fails without the change. Against
   `docs/architecture/testing.md#contract-only`, flag a test that would fail
   on a contract-preserving refactor or pass on a contract break.
10. UI and prototype parity (when any file under `web/` changes):
   - Compare rendered layout, card density, and typography (`.pp-serif` vs
     `.pp-letter-font`) against `web/src/routes/prototype/penpal/` and the
     linked issue's baseline; flag unapproved reductions or missing screens.
   - Verify CSS cascade safety: element resets live in `@layer base` and
     reusable classes live in `@layer components` so Tailwind utilities such as
     `mt-*`, `mb-*`, and `font-semibold` actually apply in `getComputedStyle`.
   - Verify enter/exit motion on overlays, bottom sheets, bottom navigation,
     toasts, and tab transitions, honoring `prefers-reduced-motion: reduce`.
   - Verify distinct fallback rendering when avatar or photo requests return
     `404`, plus clear empty and error states.
   - Verify both mobile (`320px/150%`, `360px`) overflow safety and desktop
     (`1280px`) usability—especially wide dashboard/world layouts and an
     unambiguous effective runtime status banner when calls are paused or
     workers are disabled.
11. Regression risk: missing tests, unsafe defaults, or operational ambiguity.

## Output

Return a concise review with this shape:

```text
## heyagent Subagent Review

Decision: approve | changes-requested
Head: <exact PR head SHA reviewed>

UI Verification: <required when web/ changes: prototype comparison, computed styles, motion, 404 fallback, mobile/desktop viewports>

Findings:
- severity: path#symbol - concrete issue

Metadata:
- issue:
- milestone:
- labels:
- size:
- checks:

Residual Risk:
- ...
```

If there are no blocking findings, say `Decision: approve` and list any
non-blocking residual risk. Do not apply GitHub labels yourself. The
orchestrating agent or maintainer records the review comment and controls
`review:*` labels.
