#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
umask 077
mkdir -p data backups
if [[ -s data/library.sqlite ]]; then
  docker compose run --rm --no-deps --build app node db.mjs backup
fi
docker compose up -d --build --wait
