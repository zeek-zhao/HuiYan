#!/usr/bin/env bash
set -Eeuo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "$0")" && pwd)"
# shellcheck source=lib/common.sh
source "$SCRIPT_DIR/lib/common.sh"
require_docker

docker run --rm \
	-v "$PROJECT_ROOT:/workspace" \
	-w /workspace \
	golang:1.24.5-alpine \
	sh -ec '
	unformatted="$(gofmt -l $(find cmd internal -type f -name "*.go"))"
	if [ -n "$unformatted" ]; then
		printf "以下 Go 文件尚未 gofmt：\n%s\n" "$unformatted" >&2
		exit 1
	fi
	go test ./...
	go vet ./...
	go build -o /tmp/huiyan-api-check ./cmd/api
'