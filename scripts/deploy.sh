#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
umask 077
mkdir -p backups/mysql
docker compose config --quiet
docker compose up -d --wait db
docker build -t truyen-audio-app:latest .
docker compose run --rm --no-deps backup manual
docker compose up -d --no-build --wait
