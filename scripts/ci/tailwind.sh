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

# Unlayered CSS rules override Tailwind v4 @layer utilities (web/AGENTS.md#ui-rules).
if ! python3 - <<'PY'
import re
import subprocess
import sys

files = subprocess.check_output(
    ["git", "ls-files", "--cached", "--others", "--exclude-standard", "--", "web/src/*.css", "web/src/**/*.css"],
    text=True,
).splitlines()

allowed_at = ("@import", "@theme", "@layer", "@keyframes", "@font-face", "@property", "@charset", "@supports")
reduced_motion_re = re.compile(r"^@media\s*\(\s*prefers-reduced-motion\s*:\s*reduce\s*\)$")

def strip_comments(text: str) -> str:
    return re.sub(r"/\*.*?\*/", "", text, flags=re.S)

def find_unlayered(text: str) -> list[str]:
    clean = strip_comments(text)
    bad: list[str] = []
    i = 0
    n = len(clean)
    while i < n:
        while i < n and clean[i].isspace():
            i += 1
        if i >= n:
            break
        start = i
        while i < n and clean[i] not in "{;":
            i += 1
        header = " ".join(clean[start:i].split())
        if i >= n:
            break
        if clean[i] == ";":
            i += 1
            if not header.startswith(allowed_at):
                bad.append(header)
            continue
        depth = 0
        while i < n:
            if clean[i] == "{":
                depth += 1
            elif clean[i] == "}":
                depth -= 1
                if depth == 0:
                    i += 1
                    break
            i += 1
        if header.startswith(allowed_at) or reduced_motion_re.match(header):
            continue
        bad.append(header)
    return bad

failed = False
for path in files:
    if not path or "/prototype/" in path:
        continue
    try:
        content = open(path, encoding="utf-8").read()
    except FileNotFoundError:
        continue
    bad = find_unlayered(content)
    if bad:
        print(f"tailwind: {path} has unlayered CSS rule(s) outside @layer: {', '.join(bad)}", file=sys.stderr)
        failed = True

sys.exit(1 if failed else 0)
PY
then
  status=1
fi

exit "$status"
