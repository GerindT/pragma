#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$ROOT_DIR"

for cmd in docker go npm; do
  if ! command -v "$cmd" >/dev/null 2>&1; then
    echo "Error: required command not found: $cmd" >&2
    exit 1
  fi
done

if [[ ! -f backend/.env ]]; then
  echo "Error: backend/.env not found. Copy backend/.env.example to backend/.env" >&2
  exit 1
fi

cleanup() {
  echo ""
  echo "==> Stopping services..."
  jobs -pr | xargs -r kill 2>/dev/null || true
  docker compose down 2>/dev/null || true
}
trap cleanup EXIT INT TERM

prefix() {
  local tag=$1
  while IFS= read -r line || [[ -n "$line" ]]; do
    printf '[%s] %s\n' "$tag" "$line"
  done
}

echo "==> Starting PostgreSQL (Docker)"
docker compose up -d

echo "==> Waiting for PostgreSQL to be ready..."
for i in $(seq 1 30); do
  if docker compose exec -T postgres pg_isready -U pyramid -d pyramid_backstage >/dev/null 2>&1; then
    break
  fi
  if [[ $i -eq 30 ]]; then
    echo "Error: PostgreSQL did not become ready in time" >&2
    exit 1
  fi
  sleep 1
done

echo "==> All services starting"
echo "    Frontend  http://localhost:5173"
echo "    Backend   http://localhost:8080"
echo "    Database  localhost:5433"
echo "    Press Ctrl+C to stop"
echo ""

set +e
docker compose logs -f postgres 2>&1 | prefix db &
( cd "$ROOT_DIR/backend" && go run cmd/server/main.go ) 2>&1 | prefix api &
( cd "$ROOT_DIR/frontend" && npm run dev -- --host 0.0.0.0 ) 2>&1 | prefix web &

wait
