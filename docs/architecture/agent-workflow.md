---
type: Architecture
title: Agent Workflow
description: GitHub issue/PR workflow, label rules, the subagent review gate, OKF v0.3 document format, the path#anchor reference rule, and document size limits for heyagent.
tags: [architecture, workflow, okf, review-gate]
status: draft
---

# Agent Workflow

heyagent uses directory-local `AGENTS.md` files, OKF v0.3 metadata and indexes, and
temporary work notes instead of a project-wide memory tree. The workflow is
adapted from Flick (`Felix-LeeSM/flick-drop`, `docs/architecture/agent-workflow.md`).

## Entry Rule

1. Read root `AGENTS.md`.
2. Read the nearest `AGENTS.md` for files being changed.
3. Use root `index.md` to locate plans, architecture docs, and work notes.
4. Read matching `docs/work/active/*.md` when one exists.
5. Read the `docs/plans/heyagent.md` sections for the affected surface.

## Default Work Path

```text
user request
  -> inspect current repository and GitHub state
  -> find or create the milestone (M1-M5 in docs/plans/heyagent.md)
  -> find or create the issue
  -> define acceptance criteria
  -> create a linked worktree from origin/main
  -> implement within issue scope
  -> run local checks
  -> open PR
  -> pass GitHub checks
  -> pass the subagent review gate
  -> squash merge
```

Do not implement on `main` and do not commit directly to local `main`. Open one
PR per work unit; if a unit has no issue, create one so the PR can say
`Closes #number`.

## Milestones

GitHub milestones mirror `docs/plans/heyagent.md#milestones`.

## Issues

An issue is the default unit of work: small enough for one PR, with goal, scope,
acceptance criteria, affected areas, required reading, test plan, and out of
scope (`.github/ISSUE_TEMPLATE/task.yml`).

## Milestone and Issue Decomposition <a id="milestone-and-issue-decomposition"></a>

When turning a plan document (`docs/plans/*.md`) or a prototype
(`web/src/routes/prototype/penpal/`) into a milestone and issues, keep every
visual and interaction contract explicit inside the issue body so requirements
cannot evaporate during splitting:

1. **Prototype and plan baseline**: Link the exact reference files and
   `path#anchor` entries, and list both the elements to **keep** (layout, card
   density, typography such as `.pp-serif`/`.pp-letter-font`, icons, charts) and
   the elements to **remove** by product decision (for example,
   `docs/plans/heyagent/goals-and-scope.md#ui-cleanup`).
2. **Viewport contract**: State exact layout expectations for `320px` at 150%
   text size, `360px` at 100% text size, and desktop `1280px` (centered phone
   frame for user screens versus wide `max-w-6xl` dashboard for operator and
   world screens).
3. **Motion, feedback, and fallback contract**: Specify enter/exit transitions
   (honoring `prefers-reduced-motion: reduce`), toast feedback triggers, empty
   and error states, and distinct fallbacks when avatar or photo requests return
   `404`.
4. **Backend DTO contract**: List the public API fields required to render the
   screen without mock placeholders, and confirm private data exclusions.
5. **Browser and computed-style checks**: Name the checks that fail before the
   change (`scripts/ci/browser.sh`, `scripts/ci/passkey-smoke.sh`, and
   `getComputedStyle` margin/font assertions when styling changes).

## Branches

Branch names include the issue number: `feature/<n>-<slug>`, `fix/<n>-<slug>`,
`docs/<n>-<slug>`, `chore/<n>-<slug>`.

## Pull Requests

Every PR:

- targets `main`
- links an issue with `Closes #n`, `Fixes #n`, or `Resolves #n`
- has a milestone
- fills every section of `.github/pull_request_template.md`
- has no unchecked `- [ ]` items before merge
- stays within 10 changed files and 500 changed lines unless `Size exception:`
  explains why (initial scaffold, generated lockfiles, mechanical renames)
- has exactly one `type:*`, at least one `area:*`, and exactly one `risk:*`
  label

## Labels <a id="labels"></a>

Families: `type:*` (`feature`, `bug`, `docs`, `chore`), `area:*`, `risk:*`
(`low`, `medium`, `high`), `review:*` (`needed`, `approved`,
`changes-requested`).

Path to label mapping:

- `.github/*` -> `area:github`; `.github/workflows/*`, `scripts/ci/*` ->
  `area:ci` + `risk:medium` or higher
- `.agents/skills/pr-review/SKILL.md` -> `risk:high`
- `cmd/*`, `internal/httpapi/*` -> `area:api`
- `internal/genai/*`, `internal/persona/*`, `internal/world/*`, `internal/letters/*`, `internal/memory/*`, `internal/budget/*` -> `area:analysis` + `risk:medium`
  or higher (add `area:security` when changing `internal/memory/*` or privacy/disclosure rules)
- `internal/photos/*`, object storage code -> `area:storage` + `risk:medium` or
  higher
- auth, sessions, authorization, privacy rules -> `area:security` +
  `risk:medium` or higher
- `Dockerfile`, `scripts/check-release.sh`, `scripts/image.sh`, `scripts/publish.sh`,
  `deploy/*` -> `area:deploy` + `risk:medium` or
  higher
- `web/*` -> `area:web`; `docs/*` -> `area:docs`

## Worktrees <a id="worktrees"></a>

Run `git worktree list` before starting work. From any checkout, run
`scripts/worktree.sh chore/44-review-gate` with the actual issue branch.
The helper validates an open milestone issue, fetches main and creates a
sibling directory under `heyagent-worktrees/`. When the local ignored
prototype (`web/src/routes/prototype/penpal`) exists in the primary checkout,
the helper copies it into the new worktree so both the implementer and the
independent reviewer can compare against the original design without tracking
prototype assets in Git. Use a separate linked worktree for each issue,
including docs and CI work. Run checks in that directory. Never stash, reset
or copy another worktree's changes into a PR. Push only the topic branch and
open a PR against main.

After merge, from a different checkout, verify the PR is merged, its head
matches the worktree commit and `git status --short` is empty. Remove the
gitignored local prototype copy (`rm -rf <worktree>/web/src/routes/prototype`)
and check for other ignored local assets before `git worktree remove <path>`.
Keep the worktree if any work remains. Never force removal.

## Review Gate <a id="review-gate"></a>

1. Open a draft with the template, matching milestone and issue, path labels
   and `review:needed`. Every change goes through a PR, including urgent fixes.
2. Run CI locally. Spawn a read-only local reviewer in a clean context using
   `.agents/skills/pr-review/SKILL.md`. Never request the GitHub Codex bot.
   The implementing agent cannot approve its own changes. On findings,
   record `review:changes-requested`, fix, verify and request a fresh review.
3. A maintainer records the independent verdict in a new PR comment. Its
   first three nonempty lines must be `## heyagent Subagent Review`,
   `Decision: approve` and `Head: <full current PR SHA>`. When the PR changes
   any file under `web/`, the comment must also contain a non-empty
   `UI Verification: <summary>` line covering prototype comparison, CSS
   layer/computed-style checks, motion, fallbacks, and viewport verification.
   Include findings, test evidence and residual risk. A later trusted review
   supersedes it.
4. Mark ready after approval. Remove all review labels, then set only
   `review:approved` strictly after the comment timestamp (wait one second).
   After a new commit or edited review, repeat review and label application.
   Resolve conversations and outstanding GitHub change requests.
5. From the issue worktree run `scripts/merge.sh 45` with the actual PR
   number. It checks main ancestry, successful CI and review status, live
   metadata and the exact local head before squash merge. No direct push,
   admin override, auto-merge or local branch deletion during merge.

The server must require PRs, current main, resolved conversations and both
`Checks` and `Review gate` from GitHub Actions including for admins.
The native approval count is zero for a single maintainer. As in flick-drop,
the gate verifies the maintainer's attestation, not the reviewer's identity.
An owner, member or collaborator must post the verdict. The workflow uses
default-branch code with no PR checkout. The initial validator is pinned
by digest for the exact main commit before installation. PR workflows can
change their own YAML, so review workflow edits as high risk. Fork tokens
may lack status write access. Never grant them secrets or bypass the gate.

The validator requires `risk:high` and `area:security` for gate, merge
helper and reviewer skill changes, and `risk:high` with a real size
exception above 10 files or 500 lines. CI tests the validator with synthetic
PRs. PR events, reviews and PR comments refresh the commit status.

## Work Notes

Use `docs/work/active/<date>-<slug>.md` only for multi-step work that needs a
side-channel decision log or verification evidence. When finished, move durable
conclusions into `docs/plans/` or `docs/architecture/` and delete the note.

## OKF v0.3 Format <a id="okf-format"></a>

heyagent follows the Open Knowledge Format v0.3 specification
(<https://github.com/open-knowledge-format/open-knowledge-format/blob/main/SPEC.md>).
`scripts/ci/docs.sh` runs `go run ./cmd/doclint` over every git-tracked file and
fails CI on any rule below.

- Root `index.md` starts with frontmatter whose keys come only from
  `okf_version`, `title`, `description`, `license`, or `x-*`, and
  `okf_version` is the quoted string `"0.3"`.
- Subdirectory `index.md` files and any `log.md` have no frontmatter. Each
  subdirectory `index.md` is linked from its nearest ancestor `index.md`.
- Every other tracked `.md` file outside dot directories, plus every
  `AGENTS.md` (including `.agents/AGENTS.md` and `.github/AGENTS.md`), is a
  concept: its first line opens one YAML frontmatter mapping with keys in the
  order `type`, `title`, `description`, optional `tags` (a list) and `status`
  (`draft`, `stable`, `deprecated`); extension keys use `x-<producer>-<name>`.
- Each concept appears in its nearest ancestor `index.md` as the exact bullet
  `* [<title>](<path relative to that index.md>) - <description>`, copied from
  its frontmatter.

The root README.md uses the Project type. Type vocabulary, keyed by path in `cmd/doclint/main.go` `typeByPathPrefix`:
`Agent Guide` (`AGENTS.md`), `Architecture` (`docs/architecture/*.md`), `Plan`
(`docs/plans/*.md`), `Runbook` (`docs/runbook/*.md`), `Work Note`
(`docs/work/active/*.md`). A new document area adds its type there and here.

OKF v0.3 leaves files under directories whose names start with `.` out of the
bundle, so `.github/pull_request_template.md` (copied into PR bodies) and
`.agents/skills/*/SKILL.md` (skill validators reject unknown keys) carry no OKF
frontmatter.

## References <a id="references"></a>

Point at part of a file with `path#anchor`, in docs, source comments, commit
messages, and issue or PR text alike. `scripts/ci/docs.sh` checks every
reference in tracked files, and a reference whose file or anchor no longer
exists fails CI.

- In a Markdown file, the anchor is an explicit marker `<a id="kebab-id"></a>`
  at the end of the target heading or at the start of the target list item;
  `rg 'kebab-id'` then finds the definition and every reference.
- In a source file, the anchor is a symbol name (function, type, constant, CSS
  class) that appears as a whole word in that file.
- Backticked or bare `path#anchor` text resolves from the repository root.
  Markdown links resolve from the linking file (OKF links) and must point at
  an existing file and anchor; a link inside the same document may use the
  bare `#kebab-id` form.
- Line numbers, numbered section references, and quoted heading titles after a
  path fail the check; link milestone sections as
  `docs/plans/heyagent.md#milestones`.

## Document Size Limits <a id="document-size-limits"></a>

`scripts/ci/docs.sh` fails CI when a tracked file exceeds a limit, measured in
UTF-8 bytes (one Hangul syllable is three bytes; 1 KiB is 1024 bytes). Split a
document and link to the detail instead of deleting rules to fit.

| Target | Limit |
| --- | --- |
| Sum of the `AGENTS.md` chain from root to the deepest directory | 24 KiB |
| Root `AGENTS.md` | 10 KiB |
| Single subdirectory `AGENTS.md` | 8 KiB |
| Single `docs/**/*.md` document | 32 KiB |
