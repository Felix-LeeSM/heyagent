---
okf_version: "0.3"
---

# Project

* [Letterway](README.md) - 일본어와 영어로 천천히 편지를 주고받는 초대 전용 AI 펜팔 프로젝트.

# Agent Guide

* [letterway Agent Guide](AGENTS.md) - Root guide for letterway project shape, directory principles, required reading, hard privacy and cost rules, and development standards.
* [.agents Guide](.agents/AGENTS.md) - Policy for repo-owned agent skills, the PR review subagent contract, and keeping workflow rules in directory-local guides.
* [.github Guide](.github/AGENTS.md) - GitHub Actions boundaries, production Environment secrets, branch policy, and the mandatory PR review gate for letterway.
* [prototype Guide](prototype/AGENTS.md) - Boundary for the self-contained single-file HTML prototype under prototype/, generated from the SvelteKit app in web/.
* [scripts Guide](scripts/AGENTS.md) - Repository check scripts under scripts/ci that CI and local runs share.
* [tests Guide](tests/AGENTS.md) - Cross-component and Playwright browser verification scripts for layout wrapping, 320px/150% sizing, and single-file prototype checks.
* [internal Guide](internal/AGENTS.md) - Go package map under internal/, the pure core and impure shell split, and Go testing rules for letterway.
* [web Guide](web/AGENTS.md) - SvelteKit static frontend for letterway, covering build output, Biome, svelte-check, and Vitest gates, UI rules, the pure domain layer, and web testing specifics.

# Subdirectories

* [docs](docs/index.md) - Plans, architecture decisions, runbooks, and work notes.
