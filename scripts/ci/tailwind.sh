#!/usr/bin/env bash
set -euo pipefail

# Svelte files style only with Tailwind classes; inline styles may only pass CSS custom properties (web/AGENTS.md#ui-rules).
# scripts/ci/tailwind-allowlist.txt lists files not yet migrated; it may only shrink.
allowlist=scripts/ci/tailwind-allowlist.txt

allowed=()
while IFS= read -r line; do allowed+=("$line"); done < <(grep -v '^#' "$allowlist" | sed '/^$/d')
status=0

uses_raw_style() {
  local file=$1
  grep -qE '<style([[:space:]>]|$)' "$file" && return 0
  grep -qE 'style=\{' "$file" && return 0
  grep -qE 'style:[a-z]' "$file" && return 0
  grep -oE 'style="[^"]*"' "$file" |
    grep -vqE '^style="([[:space:]]*--[a-z0-9-]+:[^;"]*;?)+[[:space:]]*"$' && return 0
  return 1
}

is_allowed() {
  local file=$1 a
  for a in ${allowed[@]+"${allowed[@]}"}; do [[ "$a" == "$file" ]] && return 0; done
  return 1
}

while IFS= read -r file; do
  [[ -f "$file" ]] || continue
  if uses_raw_style "$file"; then
    if ! is_allowed "$file"; then
      echo "tailwind: $file uses <style> or a non-custom-property inline style" >&2
      status=1
    fi
  elif is_allowed "$file"; then
    echo "tailwind: $file is migrated; remove it from $allowlist" >&2
    status=1
  fi
done < <(git ls-files --cached --others --exclude-standard -- 'web/src/*.svelte')

for a in ${allowed[@]+"${allowed[@]}"}; do
  if [[ ! -f "$a" ]]; then
    echo "tailwind: $a no longer exists; remove it from $allowlist" >&2
    status=1
  fi
done

exit "$status"
