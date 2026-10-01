# 本地与 Jenkins 执行

## 环境要求

- Docker Engine 与 Docker Compose 插件。
- Git；如需提交，配置 `user.name` 和 `user.email`。
- 宿主机不要求安装 Go 或 Node.js/npm；标准构建、测试和检查均在容器执行。

## 约定命令

当前提供以下入口：

```sh
./scripts/dev.sh up
./scripts/dev.sh down
./scripts/dev.sh logs
./scripts/ci.sh
./scripts/ci.sh --help
```

`dev.sh` 管理本地服务；`ci.sh` 供本地和 Jenkins 共用，依次执行 Shell 静态检查、Go 格式/测试/vet/构建、前端 Prettier/类型检查/生产构建、Compose 构建、隔离网络中的 Playwright E2E 和变更记录审查门禁。独立子脚本支持按需调用。

默认只绑定本机回环地址：前端 `http://127.0.0.1:8080`，API 健康检查 `http://127.0.0.1:18080/healthz`。可通过 `.env` 覆盖主机端口；真实密钥不得写入该文件或提交到 Git。

## Jenkins 调用约定

流水线只调用仓库顶层入口，不复制业务检查命令：

```groovy
stage('质量门禁') {
  steps {
    sh './scripts/ci.sh'
  }
}
```

- Agent 需有 Docker daemon 权限；采用受信任的隔离执行节点，不向不可信 PR 暴露宿主机密钥。
- CI 环境变量仅通过 Jenkins 凭据系统注入；真实行情凭据在演示数据阶段不需要。
- 任一子脚本失败必须令顶层脚本和 Jenkins 阶段失败；报告作为构建产物保存，不写入源码目录。
- PR 构建需获取目标分支；审查脚本使用 Jenkins `CHANGE_TARGET` 计算 `origin/<目标分支>` 基线，也可显式传入 `REVIEW_BASE`。普通本地执行默认比较 `HEAD^`。
- `check-review.sh` 执行确定性的差异/记录门禁，不调用未授权的 AI 服务；提交前的语义审查仍按 AI 实现框架完成并记录。
- 并行构建通过 `COMPOSE_PROJECT_NAME` 设置独立 Compose 项目名，并通过 `CI_BUILD_TAG` 隔离临时镜像，避免共享容器、网络和标签冲突。
- E2E 使用单独随机 Compose 项目、自动分配宿主端口及 Playwright 1.55.1 浏览器容器；测试结束时自动清理容器和网络。
- 流水线结束时清理本次创建的容器和网络，即使检查失败也要执行清理。

## 脚本设计约束

- 每个脚本有单一职责、清晰参数、可读帮助和确定退出码；脚本可从任意当前目录安全定位仓库根目录。
- Bash 脚本使用严格模式并引用变量；避免依赖 `jq` 等非基础工具，复杂 JSON 使用语言标准库解析。
- 顶层脚本只校验环境、排序调用和汇总结果；共享函数放独立库，不互相 `source` 可执行入口。
- 提供 `--help`、失败时的可行动错误提示和安全的清理路径；重复执行应幂等。
- 不在脚本中硬编码密钥、个人路径、固定端口假设或需要交互输入的步骤。