---
type: Agent Guide
title: UI Primitives Guide
description: Domain-blind shadcn-svelte primitive catalog, data-slot and Cool Sage token rules, and ModalDialog ownership under web/src/lib/components/ui/.
tags: [agent-guide, web, design-system]
---

# `web/src/lib/components/ui/` Guide

This directory owns the domain-blind `shadcn-svelte` primitive catalog built on
`bits-ui`, `clsx`, `tailwind-merge`, and `tailwind-variants`
(`docs/architecture/web-architecture.md#design-system`).

- Every `.svelte` file here exposes `data-slot="<name>"` on its root element
  and merges caller `class` props through `cn()` from `#lib/ui/cn`.
- Import `tv` and `cn` from `#lib/ui/cn.ts` so `TW_MERGE_CONFIG` keeps custom
  `@theme` font-size (`text-micro`, `text-caption`, `text-body`, `text-title`)
  and radius (`rounded-tile`, `rounded-panel`, `rounded-sheet`) tokens distinct
  from color tokens during Tailwind merge.
- Map variants (`buttonVariants`, `badgeVariants`, `cardVariants`) exclusively
  to Cool Sage semantic tokens (`bg-primary`, `bg-accent-soft`, `bg-tile`,
  `bg-error-bg`, `text-ink-1`, `border-border`).
- Keep primitives domain-blind: forbid imports from `#lib/domain`,
  `#lib/platform`, `#lib/state`, `#lib/screens`, and `src/routes/`.
- Default `Button` `type` to `'button'` when `href` is absent, and expose
  `ref = $bindable(null)` for focus restoration.
- Avoid `<style>` blocks in new primitives. Only `ModalDialog.svelte` and
  `ToastLayer.svelte` keep `<style>` rules in `scripts/ci/tailwind-allowlist.txt`.
- Keep `ModalDialog.svelte` as the sole `<dialog>` `showModal()` owner
  (`scripts/ci/modal-dialog.sh`).
- Use explicit transition properties (`transition-colors`,
  `transition-[opacity,transform]`) instead of `transition-all`.
