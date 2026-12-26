---
type: Agent Guide
title: Reply Store Guide
description: Assemble owner-scoped inputs and fence every reply write by job generation.
tags: [agent-guide, go]
---

# Reply Store Guide

Assemble owner-scoped inputs and fence every reply write by job generation. Keep I/O outside the pure functions in `internal/letters/store`.
Run `go test -race ./internal/letters/store/...` for package changes.
