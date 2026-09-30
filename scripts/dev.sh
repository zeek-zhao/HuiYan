#!/usr/bin/env bash
set -Eeuo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "$0")" && pwd)"
# shellcheck source=lib/common.sh
source "$SCRIPT_DIR/lib/common.sh"

usage() {
	cat <<'EOF'
用法：./scripts/dev.sh <命令>

命令：
  up       构建并在后台启动服务
  down     停止并移除本项目容器
  logs     跟踪服务日志
  ps       显示服务状态
EOF
}

command="${1:-}"
if [[ "$command" == "-h" || "$command" == "--help" ]]; then
	usage
	exit 0
fi

require_docker
case "$command" in
	up) compose up --build -d ;;
	down) compose down ;;
	logs) compose logs -f "${2:-}" ;;
	ps) compose ps ;;
	*) usage >&2; exit 2 ;;
esac