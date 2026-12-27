---
type: Agent Guide
title: Model Integrations Guide
description: Keep external AI model HTTP clients behind the shared genai.Client contract and budget ledger.
tags: [agent-guide, go]
---

# Model Integrations Guide

`internal/genai` defines the minimal `Client` interface, `Request`, and
canonical errors (`ErrResponse`, `ErrConfig`, `ErrTemporary`) for `L1` outbound
model adapters (`docs/architecture/backend-architecture.md#gemini-client`).

- Every concrete provider adapter lives in a named subdirectory such as
  `internal/genai/gemini` (paid Gemini Flex) or `internal/genai/localqwen`
  (loopback-only development adapter excluded from `-tags release` builds).
- Require a committed `internal/budget/store` reservation (`ReserveWith` for
  paid Flex, `ReserveLocalWith` for local Qwen) before any external model
  request leaves the process, and settle every call afterward.
- Never import `internal/httpapi` or log prompt, response, or credential data.
- Run `go test -race ./internal/genai/...` for package changes.
