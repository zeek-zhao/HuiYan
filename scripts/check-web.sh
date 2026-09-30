#!/usr/bin/env bash
set -Eeuo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "$0")" && pwd)"
# shellcheck source=lib/common.sh
source "$SCRIPT_DIR/lib/common.sh"
require_docker

build_tag="${CI_BUILD_TAG:-local-$$}"
build_tag="${build_tag,,}"
build_tag="${build_tag//[^a-z0-9_.-]/-}"
image_tag="huiyan-web-check:$build_tag"
trap 'docker image rm "$image_tag" >/dev/null 2>&1 || true' EXIT

docker build \
	--file "$PROJECT_ROOT/deploy/web.Dockerfile" \
	--tag "$image_tag" \
	"$PROJECT_ROOT"