#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
docker compose config --quiet
docker compose up -d --wait db
docker build -t truyen-audio-app:candidate .
docker compose run --rm --no-deps backup manual
previous=$(docker image inspect --format '{{.Id}}' truyen-audio-app:latest 2>/dev/null || true)
if [[ -n "$previous" ]]; then
  docker tag "$previous" truyen-audio-app:previous
fi
docker tag truyen-audio-app:candidate truyen-audio-app:latest
if ! docker compose up -d --no-deps --no-build --wait --wait-timeout 90 app; then
  if [[ -n "$previous" ]]; then
    docker tag "$previous" truyen-audio-app:latest
    docker compose up -d --no-deps --no-build --wait --wait-timeout 90 app
  fi
  exit 1
fi
docker compose up -d --no-deps backup
