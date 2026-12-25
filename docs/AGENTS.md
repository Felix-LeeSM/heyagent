---
type: Agent Guide
title: docs Guide
description: Routing rules for plans, architecture decisions, runbooks, and active or archived work notes in letterway.
tags: [agent-guide, docs]
---

# `docs/` Guide

Use docs as the durable source of truth for decisions, not as a dump of every
agent step.

Routing:

- `plans/`: reviewed specs and milestone plans (`docs/plans/letterway.md`).
- `architecture/`: durable technical decisions and contracts.
- `runbook/`: operational procedures (create it with the first runbook).
- `work/active/`: temporary notes for in-progress multi-step work (create it
  with the first note).

When a plan decision becomes durable and the plan grows past its purpose, move
the decision into `architecture/` and link it from the plan.

Documentation principles:

- Write user-facing plan and product docs in Korean; write agent guides,
  skills, and templates in English.
- Document residual risk plainly. Do not overclaim privacy: the operator can
  read the database and photo bucket.
- Prefer one durable decision in one place over repeated explanations.
- Directory-local `AGENTS.md` files carry working rules; avoid a separate
  principles document unless the rules outgrow this structure.
