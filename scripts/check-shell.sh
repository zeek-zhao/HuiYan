#!/usr/bin/env bash
set -Eeuo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "$0")" && pwd)"
# shellcheck source=lib/common.sh
source "$SCRIPT_DIR/lib/common.sh"
require_docker

docker run --rm \
	-v "$PROJECT_ROOT/scripts:/scripts:ro" \
	koalaman/shellcheck:v0.10.0 \
	-P /scripts \
	-x \
	/scripts/dev.sh \
	/scripts/check-api.sh \
	/scripts/check-web.sh \
	/scripts/check-shell.sh \
	/scripts/check-review.sh \
	/scripts/check-docker.sh \
	/scripts/check-e2e.sh \
	/scripts/ci.sh \
	/scripts/lib/common.sh