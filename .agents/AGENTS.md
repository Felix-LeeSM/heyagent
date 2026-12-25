---
type: Agent Guide
title: .agents Guide
description: Policy for repo-owned agent skills, the PR review subagent contract, and keeping workflow rules in directory-local guides.
tags: [agent-guide, skills]
---

# `.agents/` Guide

This directory holds repo-owned agent skills.

Current policy:

- Do not copy a memory tree from another project.
- Add a skill only when repeated letterway work needs a reusable method.
- Skill bodies live under `.agents/skills/<name>/SKILL.md`. Claude Code loads
  each one through a symlink `.claude/skills/<name>` ->
  `../../.agents/skills/<name>`; add that symlink with every new skill.
- Keep skills repo-agnostic where practical and link to letterway docs for local
  policy.
- Directory-local `AGENTS.md` files and `docs/work/active/*.md` are the
  first-line workflow mechanism.

Agent workflow principles:

- The main assistant stays responsible for repo state, final decisions, and
  verification.
- Skills encode stable workflow, not one-off project memory.
- PR review spawns a separate read-only reviewer subagent and passes
  `.agents/skills/pr-review/SKILL.md` as the review contract.
- A rule that belongs to a code or docs boundary goes in that directory's
  `AGENTS.md`, not in a skill.
