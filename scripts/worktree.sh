#!/usr/bin/env bash
set -euo pipefail

branch=${1:?expected type/issue-slug}
[[ "$branch" =~ ^(feature|docs|chore|fix)/([1-9][0-9]*)-([a-z0-9-]+)$ ]] || exit 2
issue=${BASH_REMATCH[2]}
trees=$(git worktree list --porcelain)
if grep -Eq "^branch refs/heads/(feature|docs|chore|fix)/${issue}-" <<<"$trees"; then
  echo "Issue already has a worktree" >&2
  exit 1
fi
root=$(dirname "$(git rev-parse --path-format=absolute --git-common-dir)")
dest="$(dirname "$root")/heyagent-worktrees/$issue"
gh api "repos/{owner}/{repo}/issues/$issue" | jq -e '
  .state == "open" and .milestone != null and .pull_request == null' >/dev/null
git fetch origin main
git worktree add --no-track -b "$branch" "$dest" origin/main
if [[ -d "$root/web/src/routes/prototype/penpal" && ! -L "$root/web/src/routes/prototype/penpal" && ! -e "$dest/web/src/routes/prototype/penpal" ]]; then
  mkdir -p "$dest/web/src/routes/prototype"
  cp -R "$root/web/src/routes/prototype/penpal" "$dest/web/src/routes/prototype/penpal"
fi
printf '%s\n' "$dest"
