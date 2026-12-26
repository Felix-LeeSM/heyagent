---
type: Agent Guide
title: Authentication Guide
description: Keep token hashing and session policy independent of transport.
tags: [agent-guide, go]
---

# Authentication Guide

Keep token hashing and session policy independent of transport. Keep I/O outside the pure functions in `internal/auth`.
Run `go test -race ./internal/auth/...` for package changes.
