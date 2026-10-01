#!/usr/bin/env bash
set -Eeuo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "$0")" && pwd)"
# shellcheck source=lib/common.sh
source "$SCRIPT_DIR/lib/common.sh"

if [[ "${1:-}" == "-h" || "${1:-}" == "--help" ]]; then
	cat <<'EOF'
用法：./scripts/ci.sh

按顺序执行 Shell 静态检查、Go 检查、前端构建、Docker Compose 构建和审查门禁。
需要 Docker Engine 与 Docker Compose；任一检查失败都会返回非零状态。
EOF
	exit 0
fi

if [[ $# -ne 0 ]]; then
	printf '错误：不支持的位置参数。使用 --help 查看用法。\n' >&2
	exit 2
fi

require_docker
"$PROJECT_ROOT/scripts/check-shell.sh"
"$PROJECT_ROOT/scripts/check-api.sh"
"$PROJECT_ROOT/scripts/check-web.sh"
"$PROJECT_ROOT/scripts/check-docker.sh"
"$PROJECT_ROOT/scripts/check-e2e.sh"
"$PROJECT_ROOT/scripts/check-review.sh"
printf '所有质量门禁通过。\n'