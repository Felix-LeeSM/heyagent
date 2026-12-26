---
okf_version: "0.3"
---

# Project

* [Hey Agent](README.md) - 일본어와 영어로 천천히 편지를 주고받는 초대 전용 AI 펜팔 프로젝트.

# Agent Guide

* [heyagent Agent Guide](AGENTS.md) - Root guide for heyagent project shape, directory principles, required reading, hard privacy and cost rules, and development standards.
* [.agents Guide](.agents/AGENTS.md) - Policy for repo-owned agent skills, the PR review subagent contract, and keeping workflow rules in directory-local guides.
* [.github Guide](.github/AGENTS.md) - GitHub Actions boundaries, production Environment secrets, branch policy, and the mandatory PR review gate for heyagent.
* [prototype Guide](prototype/AGENTS.md) - Boundary for the self-contained single-file HTML prototype under prototype/, generated from the SvelteKit app in web/.
* [scripts Guide](scripts/AGENTS.md) - Repository check scripts under scripts/ci that CI and local runs share.
* [tests Guide](tests/AGENTS.md) - Cross-component and Playwright browser verification scripts for layout wrapping, 320px/150% sizing, and single-file prototype checks.
* [internal Guide](internal/AGENTS.md) - Go package map under internal/, the pure core and impure shell split, and Go testing rules for heyagent.
* [Persona Catalog Guide](personas/AGENTS.md) - Embedded character sheets for the invitation-only roster.
* [Reply Store Guide](internal/letters/store/AGENTS.md) - Assemble owner-scoped inputs and fence every reply write by job generation.
* [Object Storage Guide](internal/photos/objectstore/AGENTS.md) - Keep private upload reservations and object access tied to immutable keys.
* [Public World Guide](internal/world/store/AGENTS.md) - Serialize world activity and public catalog events without reading private tables.
* [Database Test Guide](internal/db/dbtest/AGENTS.md) - Create a disposable migrated schema per PostgreSQL test.
* [Gemini Guide](internal/genai/gemini/AGENTS.md) - Send bounded Flex requests only after a committed reservation.
* [Model Integrations Guide](internal/genai/AGENTS.md) - Keep model network clients behind the paid budget ledger.
* [Budget Store Guide](internal/budget/store/AGENTS.md) - Serialize ledger changes under the settings lock.
* [Budget Guide](internal/budget/AGENTS.md) - Calculate maximum Flex reservations and select eligible waiting tasks.
* [Account Store Guide](internal/auth/store/AGENTS.md) - Persist registration, login and session changes in PostgreSQL.
* [HTTP Guide](internal/httpapi/AGENTS.md) - Handle HTTP routes, session cookies and origin checks.
* [Authentication Guide](internal/auth/AGENTS.md) - Keep token hashing and session policy independent of transport.
* [Photo Guide](internal/photos/AGENTS.md) - Normalize JPEG uploads and authorize conditional photo reads.
* [Memory Guide](internal/memory/AGENTS.md) - Validate relationship updates against scoped letter sources and owned records.
* [Letter Guide](internal/letters/AGENTS.md) - Validate outgoing letters and preserve order under context limits.
* [World Guide](internal/world/AGENTS.md) - Calculate fixed world slots, retry state and local delivery times.
* [Persona Guide](internal/persona/AGENTS.md) - Validate static character sheets and restrict prompt disclosure.
* [Database Guide](internal/db/AGENTS.md) - Forward migrations and isolated PostgreSQL tests for Hey Agent.
* [web Guide](web/AGENTS.md) - SvelteKit static frontend for heyagent, covering build output, Biome, svelte-check, and Vitest gates, UI rules, the pure domain layer, and web testing specifics.

* [deploy Guide](deploy/AGENTS.md) - Generic Kustomize resources for the Hey Agent application.

# Subdirectories

* [docs](docs/index.md) - Plans, architecture decisions, runbooks, and work notes.
