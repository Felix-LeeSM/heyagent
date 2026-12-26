---
type: Agent Guide
title: Database Test Guide
description: Create a disposable migrated schema per PostgreSQL test.
tags: [agent-guide, go]
---

# Database Test Guide

Create a disposable migrated schema per PostgreSQL test. Keep I/O outside the pure functions in `internal/db/dbtest`.
Run `go test -race ./internal/db/dbtest/...` for package changes.
