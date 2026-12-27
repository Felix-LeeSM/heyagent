---
type: Agent Guide
title: Local Qwen Guide
description: Loopback-only, !release-only OpenAI-compatible Qwen adapter serialized through the local budget ledger with no image support.
tags: [agent-guide, go]
---

# Local Qwen Guide

`internal/genai/localqwen` is a development-only `L1` adapter implementing
`internal/genai.Client` against a loopback OpenAI-compatible server
(`http://127.0.0.1:18125/v1` by default). Production `-tags release` builds
exclude this package via `cmd/heyagent/local_qwen_release.go`.

- Allow only `http://` loopback endpoints (`127.0.0.1`, `::1`, or `localhost`)
  with no userinfo, query string, or fragment; disable proxies and redirects.
- Reject image inputs (`len(r.Images) > 0 || r.Call.Photos > 0`), model
  mismatches, invalid UTF-8, and inputs over reply (12,000B) or world (4,000B)
  limits before acquiring the slot or reserving in the ledger.
- Serialize outbound calls with a 1-slot semaphore matching the local GPU
  server, reserve via `Ledger.ReserveLocalWith` (`tier = 'local'`,
  `reserved_micros = 0`), and settle every call afterward without inventing
  Gemini pricing or falling back to paid APIs.
- Require exactly one choice with `finish_reason = "stop"` and a single valid
  JSON object in `choices[0].message.content`. Never log prompts, responses,
  or raw error bodies.
- Test against local `net/http/httptest` servers and `internal/db/dbtest`. Run
  `go test -race ./internal/genai/localqwen/...` for package changes.
