#!/usr/bin/env bash
set -euo pipefail

pr=${1:?expected PR number}
[[ "$pr" =~ ^[1-9][0-9]*$ ]] || exit 2
repo=$(gh repo view --json nameWithOwner --jq .nameWithOwner)
export GH_REPO="$repo"
head=$(git rev-parse HEAD)
[[ $(git rev-parse --git-dir) != "$(git rev-parse --git-common-dir)" ]] || {
  echo "Use the issue worktree" >&2
  exit 1
}
[[ -z $(git status --porcelain) ]] || exit 1
base=$(gh api "repos/$repo/commits/main" --jq .sha)
git merge-base --is-ancestor "$base" "$head" || {
  echo "Update this branch from main and obtain a new review" >&2
  exit 1
}
gh api "repos/$repo/actions/workflows/ci.yml/runs?event=pull_request&head_sha=$head" |
  jq -e --argjson pr "$pr" '
    [.workflow_runs[] | select(any(.pull_requests[]; .number == $pr))]
    | max_by(.run_number) | .conclusion == "success"' >/dev/null
gh api "repos/$repo/commits/$head/status" |
  jq -e 'any(.statuses[]; .context == "Review gate" and .state == "success")' >/dev/null
gh pr checks "$pr" --json name,state |
  jq -e 'any(.[]; .name == "Checks" and .state == "SUCCESS")' >/dev/null
python3 scripts/ci/review_gate.py "$pr" "$head"
gh pr merge "$pr" --squash --match-head-commit "$head"
