#!/usr/bin/env bash
# Build QuangDev AI Proxy: exe Windows + binary Linux/VPS.
set -euo pipefail
cd "$(dirname "$0")"
export PATH="$HOME/workspace/tools/go/bin:$PATH"
mkdir -p dist
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o dist/QuangDevAIProxy.exe .
GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o dist/QuangDevAIProxy-linux-amd64 .
ls -la dist/
