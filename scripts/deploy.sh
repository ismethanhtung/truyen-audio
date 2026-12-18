#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
umask 077
mkdir -p data backups
docker build -t truyen-audio-app:latest .
if [[ -s data/library.sqlite ]]; then
  docker compose run --rm --no-deps app node db.mjs backup
fi
docker compose up -d --no-build --wait
