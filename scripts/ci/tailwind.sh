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

allowed_at_re = re.compile(r"^@(?:import|theme|layer|keyframes|font-face|property|charset)(?:[\s({;]|$)")
reduced_motion_re = re.compile(r"^@media\s*\(\s*prefers-reduced-motion\s*:\s*reduce\s*\)$")

def find_unlayered(text: str) -> list[str]:
    bad: list[str] = []
    i = 0
    n = len(text)

    def skip_ws_and_comments(pos: int) -> int:
        while pos < n:
            if text[pos].isspace():
                pos += 1
            elif text.startswith("/*", pos):
                end = text.find("*/", pos + 2)
                pos = n if end == -1 else end + 2
            else:
                break
        return pos

    def skip_string(pos: int) -> int:
        quote = text[pos]
        pos += 1
        while pos < n:
            if text[pos] == "\\":
                pos += 2
                continue
            if text[pos] == quote:
                return pos + 1
            pos += 1
        return n

    while True:
        i = skip_ws_and_comments(i)
        if i >= n:
            break
        parts: list[str] = []
        delim = ""
        while i < n:
            if text.startswith("/*", i):
                end = text.find("*/", i + 2)
                i = n if end == -1 else end + 2
                parts.append(" ")
            elif text[i] in ("'", '"'):
                start = i
                i = skip_string(i)
                parts.append(text[start:i])
            elif text[i] in ("{", ";"):
                delim = text[i]
                i += 1
                break
            else:
                parts.append(text[i])
                i += 1
        header = " ".join("".join(parts).split())
        if not delim:
            break
        if delim == ";":
            if header and not allowed_at_re.match(header):
                bad.append(header)
            continue
        depth = 1
        while i < n and depth > 0:
            if text.startswith("/*", i):
                end = text.find("*/", i + 2)
                i = n if end == -1 else end + 2
            elif text[i] in ("'", '"'):
                i = skip_string(i)
            elif text[i] == "{":
                depth += 1
                i += 1
            elif text[i] == "}":
                depth -= 1
                i += 1
            else:
                i += 1
        if allowed_at_re.match(header) or reduced_motion_re.match(header):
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
