#!/usr/bin/env bash
set -Eeuo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "$0")" && pwd)"
# shellcheck source=lib/common.sh
source "$SCRIPT_DIR/lib/common.sh"

review_base="${REVIEW_BASE:-}"
if [[ -z "$review_base" && -n "${CHANGE_TARGET:-}" ]]; then
	review_base="origin/${CHANGE_TARGET}"
fi
if [[ -z "$review_base" ]]; then
	review_base="HEAD^"
fi
if [[ "$review_base" == -* ]] || ! git -C "$PROJECT_ROOT" rev-parse --verify "$review_base^{commit}" >/dev/null 2>&1; then
	printf '审查门禁失败：无效变更基线 %q；设置 REVIEW_BASE 或获取目标分支。\n' "$review_base" >&2
	exit 1
fi

git -C "$PROJECT_ROOT" diff --check "$review_base"

if ! git -C "$PROJECT_ROOT" diff --quiet "$review_base" -- cmd internal web deploy scripts; then
	if git -C "$PROJECT_ROOT" diff "$review_base" -- docs/记录/迭代变更记录.md | grep -q '^+'; then
		:
	else
		printf '审查门禁失败：代码/部署/脚本有改动，但迭代变更记录未更新。\n' >&2
		exit 1
	fi
fi

printf '结构化审查门禁通过（变更基线：%s）。请同时检查需求覆盖、数据真实性标识、安全边界和测试缺口。\n' "$review_base"
