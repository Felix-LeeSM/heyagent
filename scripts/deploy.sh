#!/usr/bin/env bash
set -euo pipefail
umask 077

digest=${1:?missing image digest}
revision=${2:?missing git revision}
[[ $digest =~ ^sha256:[0-9a-f]{64}$ && $revision =~ ^[a-f0-9]{40}$ ]] || exit 2
[[ ${DEPLOY_USER:?} =~ ^[a-z_][a-z0-9_-]*$ ]] || exit 2
[[ ${DEPLOY_HOST:?} =~ ^[0-9]{1,3}(\.[0-9]{1,3}){3}$ ]] || exit 2
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
printf '%s\n' "${DEPLOY_SSH_KEY:?}" >"$tmp/key"
printf '%s\n' "${DEPLOY_KNOWN_HOSTS:?}" >"$tmp/known_hosts"
unset DEPLOY_SSH_KEY DEPLOY_KNOWN_HOSTS
printf 'APP_IMAGE=haradwaith/letterway@%s\n' "$digest" >"$tmp/.env"
printf '%s\n' "$revision" >"$tmp/revision"
cp compose.yaml Caddyfile scripts/rollout.sh "$tmp/"
tar -C "$tmp" -cf - compose.yaml Caddyfile rollout.sh .env revision |
  ssh -T -F /dev/null -i "$tmp/key" -o IdentitiesOnly=yes -o BatchMode=yes \
    -o ConnectTimeout=10 -o ServerAliveInterval=15 -o ServerAliveCountMax=3 \
    -o StrictHostKeyChecking=yes -o UserKnownHostsFile="$tmp/known_hosts" \
    "$DEPLOY_USER@${DEPLOY_HOST}" '
      set -eu
      umask 077
      cd /opt/letterway
      mkdir -p releases
      cd "$(mktemp -d releases/release.XXXXXXXX)"
      tar -xf -
      bash rollout.sh
    '
