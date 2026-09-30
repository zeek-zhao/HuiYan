#!/usr/bin/env bash
set -Eeuo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "$0")" && pwd)"
# shellcheck source=lib/common.sh
source "$SCRIPT_DIR/lib/common.sh"

git -C "$PROJECT_ROOT" diff --check HEAD

if ! git -C "$PROJECT_ROOT" diff --quiet HEAD -- cmd internal web deploy scripts; then
	if git -C "$PROJECT_ROOT" diff HEAD -- docs/记录/迭代变更记录.md | grep -q '^+'; then
		:
	else
		printf '审查门禁失败：代码/部署/脚本有改动，但迭代变更记录未更新。\n' >&2
		exit 1
	fi
fi

printf '结构化审查门禁通过。请在提交前检查需求覆盖、数据真实性标识、安全边界和测试缺口。\n'