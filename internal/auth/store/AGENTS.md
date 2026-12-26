---
type: Agent Guide
title: Account Store Guide
description: Persist registration, login and session changes in PostgreSQL.
tags: [agent-guide, go]
---

# Account Store Guide

Persist registration, login and session changes in PostgreSQL. Keep I/O outside the pure functions in `internal/auth/store`.
Run `go test -race ./internal/auth/store/...` for package changes.
