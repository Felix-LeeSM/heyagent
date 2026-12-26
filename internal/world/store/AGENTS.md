---
type: Agent Guide
title: Public World Guide
description: Serialize world activity and public catalog events without reading private tables.
tags: [agent-guide, go]
---

# Public World Guide

Serialize world activity and public catalog events without reading private tables. Keep I/O outside the pure functions in `internal/world/store`.
Run `go test -race ./internal/world/store/...` for package changes.
