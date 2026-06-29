#!/usr/bin/env bash
set -euo pipefail

PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$PROJECT_ROOT"

pnpm --dir web install --frozen-lockfile
pnpm --dir web test
pnpm --dir web check
pnpm --dir web build

rm -rf internal/webui/dist
mkdir -p internal/webui/dist
cp -R web/build/. internal/webui/dist/

go test ./...
mkdir -p dist
GOOS=linux GOARCH=amd64 go build -trimpath -o dist/agent-linux-amd64 ./cmd/demo-agent
GOOS=linux GOARCH=arm64 go build -trimpath -o dist/agent-linux-arm64 ./cmd/demo-agent
go build -trimpath -o dist/demo-server ./cmd/demo-server

echo "Release artifacts written to $PROJECT_ROOT/dist"
