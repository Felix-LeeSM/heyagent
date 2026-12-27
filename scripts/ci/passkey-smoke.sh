#!/usr/bin/env bash
set -euo pipefail

umask 077
root=$(mktemp -d)
image=postgres:17-alpine@sha256:84962f84a57fd2e6333de040999ad81cb6497e10bbf428579955fec06c5db325
container=
srv=
cleanup() {
  if [[ -n "$srv" ]]; then
    kill "$srv" 2>/dev/null || true
    wait "$srv" || true
  fi
  if [[ -n "$container" ]]; then docker rm -f -v "$container" >/dev/null 2>&1 || true; fi
  local keep_id id
  keep_id=$(docker image inspect --format '{{.Id}}' "$image" 2>/dev/null || true)
  if [[ -n "$keep_id" ]]; then
    while IFS= read -r id; do
      if [[ -n "$id" && "$id" != "$keep_id" ]]; then
        docker image rm "$id" >/dev/null 2>&1 || true
      fi
    done < <(docker images --no-trunc --format '{{.ID}}' postgres)
  fi
  rm -rf "$root"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
go build -tags release -o "$root/app" ./cmd/heyagent
password=$(openssl rand -hex 24)
container=$(docker run --rm -d -p 127.0.0.1::5432 -e POSTGRES_PASSWORD="$password" -e POSTGRES_DB=heyagent_test "$image")
for _ in {1..50}; do
  if docker exec "$container" pg_isready -h 127.0.0.1 -U postgres -d heyagent_test >/dev/null; then break; fi
  sleep 1
done
export HEYAGENT_DATABASE_URL HEYAGENT_BOOTSTRAP_CODE
HEYAGENT_DATABASE_URL="postgres://postgres:$password@$(docker port "$container" 5432/tcp)/heyagent_test?sslmode=disable"
HEYAGENT_BOOTSTRAP_CODE=$(openssl rand -base64 32 | tr '+/' '-_' | tr -d '=')
unset GEMINI_API_KEY HEYAGENT_OCI_NAMESPACE HEYAGENT_CATALOG_JSON HEYAGENT_OCI_ACCESS_KEY HEYAGENT_OCI_SECRET_KEY
export HEYAGENT_LOCAL_AUTH=1 HEYAGENT_PAID_FLEX=0
"$root/app" migrate
"$root/app" bootstrap
"$root/app" >"$root/server.log" 2>&1 &
srv=$!
for _ in {1..50}; do
  kill -0 "$srv"
  if curl --noproxy '*' -fs http://127.0.0.1:8080/healthz >/dev/null; then break; fi
  sleep 0.2
done
kill -0 "$srv"
python3 -B tests/mail_dialogs.py
python3 -B tests/passkey_smoke.py
kill "$srv"
wait "$srv"
srv=
if grep -Fq -e 'test-unique-canary' -e "$HEYAGENT_BOOTSTRAP_CODE" "$root/server.log"; then
  echo 'Synthetic private data in server logs' >&2
  exit 1
fi
echo 'Local log canary PASS'
