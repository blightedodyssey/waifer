#!/usr/bin/env bash
# Build Waifer and its WebUI launcher from Go, Node, and Wails.
set -euo pipefail
cd "$(dirname "$0")/.."

if ! command -v wails >/dev/null 2>&1; then
    echo "wails CLI not found."
    echo "Install it with: go install github.com/wailsapp/wails/v2/cmd/wails@v2.16.0"
    exit 1
fi

if ! command -v npm >/dev/null 2>&1; then
    echo "npm is required to build the Svelte frontend."
    exit 1
fi

echo "==> Installing frontend dependencies"
npm --prefix frontend install --no-audit --no-fund

echo "==> Regenerating Wails bindings"
wails generate module

echo "==> Building windows/amd64"
wails build -platform windows/amd64 "$@"

if [[ "$(go env GOHOSTOS)" != windows ]]; then
    mkdir -p build/bin/runtime
    GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags '-H=windowsgui' \
        -o build/bin/runtime/waifer-webui.exe ./cmd/waifer-webui
fi

echo
echo "Built build/bin/waifer.exe and build/bin/runtime/waifer-webui.exe"
