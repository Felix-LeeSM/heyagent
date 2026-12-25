---
name: pr-review
description: Use when reviewing a letterway pull request, especially as a spawned reviewer subagent. Produces a structured, read-only review against letterway's issue, milestone, label, privacy, cost, directory, plan, and verification rules.
---

# letterway PR Review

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
4. `docs/plans/letterway.md` sections for the affected surface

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
8. Plan and docs: `docs/plans/letterway.md` or the owning doc changes with
   behavior.
9. Tests: local and GitHub checks match the risk and affected areas; new rules
   have a test that fails without the change. Against
   `docs/architecture/testing.md#contract-only`, flag a test that would fail
   on a contract-preserving refactor or pass on a contract break.
10. Regression risk: missing tests, unsafe defaults, or operational ambiguity.

## Output

Return a concise review with this shape:

```text
## letterway Subagent Review

Decision: approve | changes-requested
Head: <exact PR head SHA reviewed>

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
