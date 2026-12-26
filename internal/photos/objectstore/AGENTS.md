---
type: Agent Guide
title: Object Storage Guide
description: Keep private upload reservations and object access tied to immutable keys.
tags: [agent-guide, go]
---

# Object Storage Guide

Keep private upload reservations and object access tied to immutable keys. Keep I/O outside the pure functions in `internal/photos/objectstore`.
Run `go test -race ./internal/photos/objectstore/...` for package changes.
