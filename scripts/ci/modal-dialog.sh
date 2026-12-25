#!/usr/bin/env bash
set -euo pipefail

# Modals go through ModalDialog, which traps focus with showModal() (web/AGENTS.md#ui-rules).
pattern='<dialog\b|role="(alert)?dialog"|aria-modal'
if git grep --untracked -nE "$pattern" -- 'web/src/*.svelte' ':!web/src/lib/components/ui/ModalDialog.svelte'; then
  echo "modal-dialog: wrap modal surfaces in web/src/lib/components/ui/ModalDialog.svelte" >&2
  exit 1
fi
