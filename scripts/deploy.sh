#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

EC2_HOST="${EC2_HOST:-ec2-user@47.131.178.152}"
EC2_KEY="${EC2_KEY:-/Users/thanhtung/Downloads/key-pair/thongtha-sg-new.pem}"
EC2_ARCH="${EC2_ARCH:-arm64}"
EC2_DIR="${EC2_DIR:-~/truyen-audio}"

echo "==> Cross-compiling Go backend on Mac (linux/$EC2_ARCH)..."
(cd backend && CGO_ENABLED=0 GOOS=linux GOARCH="$EC2_ARCH" go build -trimpath -ldflags="-s -w" -o ../api .)

echo "==> Uploading prebuilt binary & dictionaries to EC2..."
rsync -az -e "ssh -i $EC2_KEY" api compose.yaml compose.sync.yaml "$EC2_HOST:$EC2_DIR/"
rsync -az --delete -e "ssh -i $EC2_KEY" dict/ "$EC2_HOST:$EC2_DIR/dict/"

echo "==> Restarting app container on EC2 (zero docker build)..."
ssh -i "$EC2_KEY" "$EC2_HOST" "cd $EC2_DIR && docker compose up -d --no-deps --no-build --force-recreate --wait --wait-timeout 60 app"

echo "==> Done! EC2 API is live."
