#!/usr/bin/env bash
set -euo pipefail

root=$(cd ../.. && pwd -P)
candidate=$(pwd -P)
[[ $candidate == "$root"/releases/release.* ]] || exit 1
exec 9>"$root/deploy.lock"
flock -n 9 || { echo "Deployment already running" >&2; exit 1; }
unset APP_IMAGE COMPOSE_FILE COMPOSE_PROJECT_NAME
previous=
[[ ! -e $root/pending ]] || { echo "Inspect previous incomplete rollout" >&2; exit 1; }
if [[ -f $root/current ]]; then
  previous=$(cat "$root/current")
  [[ $previous == "$root"/releases/release.* && -f $previous/.env && -f $previous/revision ]] || exit 1
else
  [[ ! -e $root/current ]] || exit 1
  ports=$(ss -H -ltn '( sport = :80 or sport = :443 )')
  containers=$(docker ps --filter publish=80 --filter publish=443 -q)
  [[ -z $ports && -z $containers ]] || { echo "Preview or other service still active" >&2; exit 1; }
fi

compose() {
  local dir=$1
  shift
  docker compose -p letterway --env-file "$dir/.env" -f "$dir/compose.yaml" "$@"
}

healthy() {
  local expected health page
  expected=$(cat "$1/revision") || return 1
  [[ $expected =~ ^[a-f0-9]{40}$ ]] || return 1
  for _ in {1..15}; do
    if health=$(curl -fsS --max-time 4 -w '%{http_code}:%header{x-letterway-revision}' \
         -o /dev/null https://letterway.makana.cc/healthz) &&
       [[ $health == "200:$expected" ]] &&
       page=$(curl -fsS --max-time 4 -w '\n%{http_code}' https://letterway.makana.cc/) &&
       [[ $page == *Letterway*$'\n200' ]]; then
      return 0
    fi
    sleep 2
  done
  return 1
}

recover() {
  trap - EXIT INT TERM HUP
  if [[ -f $root/current && $(cat "$root/current") == "$candidate" ]]; then
    rm -f "$root/pending"
    exit 0
  fi
  echo "Deployment failed, recovering" >&2
  if [[ -n $previous ]]; then
    if ! compose "$previous" up -d --force-recreate --wait --wait-timeout 60 || ! healthy "$previous"; then
      echo "Rollback failed, manual recovery required" >&2
      exit 1
    fi
  else
    compose "$candidate" down || { echo "Manual cleanup required" >&2; exit 1; }
  fi
  rm -f "$root/pending"
  exit 1
}

compose "$candidate" config -q
compose "$candidate" pull
printf '%s\n' "$candidate" >"$root/pending"
trap recover EXIT
trap 'exit 1' INT TERM HUP
compose "$candidate" up -d --force-recreate --wait --wait-timeout 60
healthy "$candidate"
mv -f "$root/pending" "$root/current"
trap - EXIT INT TERM HUP
