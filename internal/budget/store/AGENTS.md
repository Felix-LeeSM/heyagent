---
type: Agent Guide
title: Budget Store Guide
description: Serialize ledger changes under the settings lock.
tags: [agent-guide, go]
---

# Budget Store Guide

Serialize ledger changes under the settings lock. Keep I/O outside the pure functions in `internal/budget/store`.
Run `go test -race ./internal/budget/store/...` for package changes.
