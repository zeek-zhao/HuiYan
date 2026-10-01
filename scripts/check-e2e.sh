#!/usr/bin/env bash
set -Eeuo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "$0")" && pwd)"
# shellcheck source=lib/common.sh
source "$SCRIPT_DIR/lib/common.sh"
require_docker

run_id="${CI_BUILD_TAG:-local-$$}"
run_id="${run_id,,}"
run_id="${run_id//[^a-z0-9_-]/-}"
export COMPOSE_PROJECT_NAME="huiyan-e2e-${run_id:0:32}"
export API_HOST_PORT=0
export WEB_HOST_PORT=0
trap 'compose down --remove-orphans >/dev/null' EXIT

compose up --build --detach

docker run --rm \
	--network "${COMPOSE_PROJECT_NAME}_default" \
	-e PLAYWRIGHT_BASE_URL=http://web:8080 \
	-v "$PROJECT_ROOT:/workspace" \
	-w /workspace/web \
	mcr.microsoft.com/playwright:v1.55.1-noble \
	sh -ec 'npm ci && npm run format:check && npm run typecheck:e2e && npm run test:e2e'