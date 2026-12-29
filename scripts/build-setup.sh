#!/usr/bin/env bash
# Đóng gói QuangDev Ôn Thi 10 thành một file Setup Windows duy nhất.
# Payload (exe + hướng dẫn + icon) nhúng vào cmd/setup bằng go:embed.
set -euo pipefail
cd "$(dirname "$0")/.."
export PATH="$HOME/workspace/tools/go/bin:$PATH"
VERSION="${VERSION:-0.9.0}"
mkdir -p dist cmd/setup/payload
cp docs/Huong-dan-QuangDevOnThi10-chi-tiet.md cmd/setup/payload/Huong-dan-QuangDevOnThi10.md
cp assets/icon.ico cmd/setup/payload/
rm -f cmd/setup/payload/QuangDevOnThi10.exe
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o cmd/setup/payload/QuangDevOnThi10.exe .
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o "dist/QuangDevOnThi10-Setup-v${VERSION}.exe" ./cmd/setup
ls -la dist/
