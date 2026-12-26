#!/usr/bin/env bash
set -euo pipefail

golangci-lint fmt --diff ./...
golangci-lint run ./...

if [[ -z ${HEYAGENT_TEST_DSN:-} ]]; then
  password=$(openssl rand -hex 24)
  container=$(docker run --rm -d -p 127.0.0.1::5432 \
    -e POSTGRES_PASSWORD="$password" -e POSTGRES_DB=heyagent_test postgres:17-alpine@sha256:84962f84a57fd2e6333de040999ad81cb6497e10bbf428579955fec06c5db325)
  trap 'docker rm -f "$container" >/dev/null' EXIT
  for _ in {1..60}; do
    if docker exec "$container" pg_isready -h 127.0.0.1 -U postgres -d heyagent_test >/dev/null; then
      break
    fi
    sleep 1
  done
  address=$(docker port "$container" 5432/tcp)
  export HEYAGENT_TEST_DSN="postgres://postgres:$password@$address/heyagent_test?sslmode=disable"
fi
go test -count=1 -race ./...
