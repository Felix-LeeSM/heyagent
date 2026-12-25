#!/usr/bin/env bash
set -euo pipefail

scripts=()
while IFS= read -r script; do
  scripts+=("$script")
done < <(find scripts -type f -name "*.sh" | sort)

for script in "${scripts[@]}"; do
  bash -n "$script"
done
shellcheck "${scripts[@]}"
