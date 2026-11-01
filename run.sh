#!/usr/bin/env bash
set -e

DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BIN="$DIR/backend/bin/recorder-server"

build_backend_if_needed() {
    if [ ! -f "$BIN" ] || [ "$DIR/backend/cmd/server/main.go" -nt "$BIN" ] || [ "$DIR/backend/pkg/recorder/sync.go" -nt "$BIN" ]; then
        echo "Building Go recorder-server..." >&2
        cd "$DIR/backend"
        go build -o bin/recorder-server ./cmd/server
    fi
}

case "$1" in
    auth)
        build_backend_if_needed
        "$BIN" auth "${@:2}"
        exit 0
        ;;
    mcp)
        build_backend_if_needed
        exec "$BIN" mcp "${@:2}"
        ;;
    sync)
        build_backend_if_needed
        "$BIN" sync "${@:2}"
        exit 0
        ;;
    download)
        build_backend_if_needed
        "$BIN" download "${@:2}"
        exit 0
        ;;
    list)
        build_backend_if_needed
        "$BIN" list "${@:2}"
        exit 0
        ;;
    server)
        build_backend_if_needed
        echo "Starting standalone Google Recorder API & MCP server..."
        exec "$BIN" server "${@:2}"
        ;;
esac

echo "=================================================="
echo "    Google Recorder Headless API Gateway (:8091)  "
echo "=================================================="

build_backend_if_needed
echo "Launching Go recorder-server on port 8091..."
exec "$BIN" server "$@" 
