#!/usr/bin/env bash

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd -- "$SCRIPT_DIR/../.." && pwd)"
COMPOSE_FILE="$PROJECT_ROOT/deploy/compose.yaml"
COMPOSE_PROJECT_NAME="${COMPOSE_PROJECT_NAME:-huiyan}"
export COMPOSE_PROJECT_NAME

compose() {
	docker compose --project-name "$COMPOSE_PROJECT_NAME" --project-directory "$PROJECT_ROOT" -f "$COMPOSE_FILE" "$@"
}

require_docker() {
	if ! command -v docker >/dev/null 2>&1; then
		printf '错误：未找到 Docker CLI。\n' >&2
		return 1
	fi
	if ! docker info >/dev/null 2>&1; then
		printf '错误：Docker daemon 不可用。\n' >&2
		return 1
	fi
}