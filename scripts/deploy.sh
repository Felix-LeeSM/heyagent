#!/usr/bin/env bash
# shellcheck disable=SC2016 # Remote commands expand on the deployment host.
set -euo pipefail
umask 077

[[ ${DEPLOY_USER:?} =~ ^[a-z_][a-z0-9_-]*$ ]] || exit 2
[[ ${DEPLOY_HOST:?} =~ ^[0-9]{1,3}(\.[0-9]{1,3}){3}$ ]] || exit 2
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
printf '%s\n' "${DEPLOY_SSH_KEY:?}" >"$tmp/key"
printf '%s\n' "${DEPLOY_KNOWN_HOSTS:?}" >"$tmp/known_hosts"
unset DEPLOY_SSH_KEY DEPLOY_KNOWN_HOSTS
remote() {
  ssh -T -F /dev/null -i "$tmp/key" -o IdentitiesOnly=yes -o BatchMode=yes \
    -o ConnectTimeout=10 -o ServerAliveInterval=15 -o ServerAliveCountMax=3 \
    -o StrictHostKeyChecking=yes -o UserKnownHostsFile="$tmp/known_hosts" \
    "$DEPLOY_USER@${DEPLOY_HOST}" "$@"
}

if [[ ${1:-} == --check || ${1:-} == --ready ]]; then
  remote 'set -eu
    test "$(uname -m)" = aarch64
    cd /opt/heyagent
    test -w .
    for tool in ss flock curl; do command -v "$tool" >/dev/null; done
    version=$(curl --version | head -n 1 | cut -d " " -f 2)
    major=${version%%.*}
    minor=${version#*.}
    if ! { test "$major" -gt 7 || { test "$major" -eq 7 && test "${minor%%.*}" -ge 84; }; }; then
      echo "curl 7.84 or later is required" >&2
      exit 1
    fi
    docker info >/dev/null
    docker compose up --help | grep -q -- --wait-timeout
    test ! -e pending' </dev/null
  echo "SSH and host prerequisites verified"
  if [[ $1 == --ready ]]; then
    if ! address=$(dig +short heyagent.makana.cc A) || [[ $address != "$DEPLOY_HOST" ]]; then
      echo "Check production DNS" >&2
      exit 1
    fi
    remote 'set -eu
      cd /opt/heyagent
      if test ! -f current; then
        ports=$(ss -H -ltn "sport = :80 or sport = :443")
        containers=$(docker ps --filter publish=80 --filter publish=443 -q)
        test -z "$ports$containers" || { echo "Preview or other service still active" >&2; exit 1; }
      fi' </dev/null
  fi
  exit 0
fi

digest=${1:?missing image digest}
revision=${2:?missing git revision}
[[ $digest =~ ^sha256:[0-9a-f]{64}$ && $revision =~ ^[a-f0-9]{40}$ ]] || exit 2
printf 'APP_IMAGE=haradwaith/heyagent@%s\n' "$digest" >"$tmp/.env"
printf '%s\n' "$revision" >"$tmp/revision"
cp compose.yaml Caddyfile scripts/rollout.sh "$tmp/"
tar -C "$tmp" -cf - compose.yaml Caddyfile rollout.sh .env revision |
  remote '
      set -eu
      umask 077
      cd /opt/heyagent
      mkdir -p releases
      cd "$(mktemp -d releases/release.XXXXXXXX)"
      tar -xf -
      bash rollout.sh
    '
