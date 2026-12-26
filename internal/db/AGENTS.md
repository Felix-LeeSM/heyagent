---
type: Agent Guide
title: Database Guide
description: Forward migrations and isolated PostgreSQL tests for Hey Agent.
tags: [agent-guide, storage]
---

# Database Guide

Keep PostgreSQL connection and migration code in `internal/db`. Append
zero-padded SQL files in lexical order. Never edit applied files.
Run `scripts/ci/go.sh` with Docker or set `HEYAGENT_TEST_DSN` to a disposable
test database with schema creation privileges. Never use production credentials.
