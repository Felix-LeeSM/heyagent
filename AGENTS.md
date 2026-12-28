---
type: Agent Guide
title: heyagent Agent Guide
description: Root guide for heyagent project shape, directory principles, required reading, hard privacy and cost rules, and development standards.
tags: [agent-guide, root]
---

# heyagent Agent Guide

Read this file first, then read the nearest `AGENTS.md` for the directory you
will change. Browse every governed document from the repository-root
`index.md`.

## Project Shape

heyagent is an invite-only Japanese and English AI pen pal app for about
five people at `heyagent.makana.cc`. The POC contract starts at
`docs/plans/heyagent.md#goals`. The planned Go binary (`cmd/heyagent`)
serves the HTTP API and static SvelteKit build and runs reply, delivery and
world workers. Postgres owns persistent state. Shared Traefik handles TLS and Alloy
forwards metrics and logs. OCI Object Storage in `ap-osaka-1` holds
`heyagent-photos` for character images and private letter attachments.

## Directory Structure Principles <a id="directory-structure-principles"></a>

- Split directories by ownership and reason to change, not by broad technical
  labels.
- Executable entrypoints live in `cmd/`; shared Go implementation lives in named
  `internal/*` packages laid out in `internal/AGENTS.md#package-map`. Avoid
  vague `common/`, `utils/`, `shared/`, or `lib/` directories.
- The frontend lives in `web/`. Do not add a separate frontend server; the Go
  binary serves the static build.
- Component-local tests live beside the component. Cross-component and browser
  e2e tests live in `tests/`.
- A new persistent directory gets a local `AGENTS.md` that explains its
  boundary, listed in the nearest `index.md`.

## Product Principles

- heyagent uses one-time invitations, Passkeys and asynchronous letters.
- Keep private letters, photos, notes and memories scoped to the owner and
  character. Only allowlisted public work IDs can cross relationship boundaries.
- Admin APIs and screens exclude private content. The operator can read the
  database and storage buckets. Explain this limit to users.
- Identify AI pen pals at signup and on the landing page. Keep model names,
  storage details and raw error codes out of user responses and screens.
- Never ask the GitHub Codex bot for reviews. Use independent local review.

## Required Reading

- Any behavior, schema, or API change: `docs/plans/heyagent.md`.
- Agent workflow, issue/PR rules, OKF format, `path#anchor` references, or
  this guide: `docs/architecture/agent-workflow.md`.
- CI, workflows, or templates under `.github/`: `.github/AGENTS.md`.
- Docs placement: `docs/AGENTS.md`.
- Writing or changing a test: `docs/architecture/testing.md`.
- Adding a Go package: `internal/AGENTS.md#package-map`.

If `docs/work/active/*.md` exists and matches the current task, read it before
editing.

## Hard Rules

- Never log names, handles, invitation or recovery codes, credentials,
  letter text, notes, private memories, profile prose, object keys or images.
  Follow `docs/plans/heyagent/goals-and-scope.md#privacy-boundaries`.
- Use paid Gemini Flex only. Reserve budget before every reply and world call.
- Never commit API keys, S3 keys, SSH keys, `.env` files, database dumps, or
  backups. Only `DOCKERHUB_TOKEN` belongs in the GitHub `production` Environment.
- Photo bytes reach a browser only through the authorization-checked photo
  endpoint, never through a public or presigned bucket URL.
- Keep the Hey Agent Service internal (`ClusterIP`, port `8080`). Kubernetes manifests, routing, application secrets and cluster credentials belong only in private operations.

## Development Principles <a id="development-principles"></a>

- Required quality gates live in CI and `scripts/ci/all.sh` once they exist, not
  in mandatory local git hooks.
- Keep source comments minimal. Write a comment only for what the code cannot
  show (a privacy invariant, the reason for a bound, an external-API
  workaround, an ordering requirement) and keep it to one line.
- Add shared abstractions only when they remove real duplication or stabilize a
  real contract.
- <a id="pure-core"></a>Write decision logic as pure functions (same input,
  same output, no I/O) and keep them apart from impure code that reads the
  clock, randomness, storage, network, or DOM and passes values in.
  `web/AGENTS.md#pure-core` and `internal/AGENTS.md#pure-core` name the
  directories and the lint rules that hold this split.
- Update `docs/plans/heyagent.md` (or its successor architecture doc) in the
  same PR as a behavior change.
- Every `AGENTS.md` statement must be explicit and self-contained: name the
  exact file, symbol, env var, command, or value with its path. No "as
  mentioned above" and no bare pronouns referring to another section.
- Point at part of a file as `path#anchor` (a `<a id>` marker in Markdown, a
  symbol name in source), never by line or section number;
  `docs/architecture/agent-workflow.md#references` defines the rule and
  `scripts/ci/docs.sh` enforces it with the OKF checks.
- UI rules (accessible names, 360px overflow, 150% text size, modal focus
  trap, popovers, `inert`, overlay animations) live in
  `web/AGENTS.md#ui-rules`.

## Testing Principles <a id="testing-principles"></a>

`docs/architecture/testing.md` holds the full rules, examples, and the lint
rules that enforce them; read it before writing or changing a test.

- A test fails only when a contract changes; a contract-preserving refactor
  leaves every test green.
- Assert the return value, then observable state; assert a sent request only
  at an unmanaged external boundary (Gemini, OCI Object Storage, logs).
- Use real collaborators and real Postgres; replace external APIs with local
  `net/http/httptest` fakes and use synthetic fixtures only.
- Derive expected values by hand and watch each new regression test fail
  before the fix.

## Contribution rules

- Ask the user to clarify whenever goals, product direction, or requirements are
  ambiguous. Choose execution mechanics—such as task batching, work order, PR
  splitting, and review cadence—autonomously by weighing trade-offs against the
  stated goal.
- For every change, including docs and urgent fixes, use one linked worktree
  per issue via `scripts/worktree.sh` and a PR to `main`. Keep unrelated
  changes in their original worktrees. Never push or commit directly to `main`.
- Follow `docs/architecture/agent-workflow.md#review-gate`. Use a separate
  clean-context local reviewer. Never request GitHub Codex bot reviews.
  Only `scripts/merge.sh` may merge after both required checks pass.
