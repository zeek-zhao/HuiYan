# AI 调试笔记

记录可以帮助后续迭代复用的故障诊断。避免记录密钥、个人信息和不必要的完整环境输出。

## 当前环境基线

- Docker daemon 与 Compose 可用；Go 未安装在宿主机，Go 命令应通过 Docker 开发/CI 容器执行。
- Node.js 18.19.1、npm 9.2.0 可用；优先保证 Docker 内构建版本与锁文件一致。
- 宿主机可能未安装 `jq`；脚本优先使用纯 Shell，解析 JSON 时使用语言标准库，不把 `jq` 设为必需依赖。
- 工作区最初没有 Git 元数据，已初始化仓库；提交作者配置为 `Zeek Zhao <zeek.zhao@foxmail.com>`。

## Compose 项目目录与构建上下文

- 症状：`docker compose build` 报错 `lstat .../work/deploy: no such file or directory`。
- 根因：脚本显式设置 `--project-directory` 为仓库根后，Compose 中的相对 `build.context: ..` 按项目根解析到了仓库父目录。
- 解决：Compose 文件中将上下文设为 `.`，Dockerfile 路径仍相对仓库根；随后 `./scripts/ci.sh` 与 `./scripts/dev.sh up` 验证通过。

## Playwright E2E 模块解析

- 症状：Playwright 启动时报错尝试从 `node_modules/@playwright/test/index.d.ts` 执行类型声明，提示 Node 无法剥离依赖包中的 TypeScript 声明。
- 根因：测试文件放在 `tests/e2e/`，依赖安装在 `web/node_modules`，为类型检查添加的 `paths` 别名也被 Playwright 运行时加载。
- 解决：将浏览器测试移入 `web/e2e/`，与前端测试依赖同属一个模块；移除运行时别名映射，使用常规包解析。`./scripts/check-e2e.sh` 六项用例全部通过。

## 问题记录模板

### 标题：可检索的症状

- 首次出现阶段/日期：
- 复现命令与前置条件：
- 实际结果：
- 预期结果：
- 根因：
- 解决方式及受影响文件：
- 回归验证：
- 是否需要更新架构/规范：