#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

echo "==> 1/3 Building frontend (React + TypeScript + Tailwind)..."
npm --prefix frontend run build

echo "==> 2/3 Running Go tests..."
go test ./...

echo "==> 3/3 Building Linux desktop binary..."
mkdir -p build/bin
# On Linux, Wails requires GTK3 and WebKit2GTK development headers (e.g. libgtk-3-dev libwebkit2gtk-4.1-dev).
# Pass -tags "desktop,production,webkit2_41" on modern Ubuntu/Debian/Fedora distributions.
CGO_ENABLED=1 GOOS=linux GOARCH=amd64 \
  go build -tags "desktop,production,webkit2_41" -trimpath -ldflags "-s -w" \
  -o build/bin/marchecker-linux-amd64 ./cmd/app

echo "Done: $ROOT_DIR/build/bin/marchecker-linux-amd64"
