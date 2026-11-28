# 慧眼盯盘（HuiYan）

基于 Go 与 Vue 3 的行情工作台演示版：提供市场摘要、主要指数、股票搜索与排序、浏览器本地自选、标的详情及日/周/月走势图。当前所有行情均为显式标注 `dataStatus: demo` 的演示数据，不连接真实行情供应商，不用于投资决策。

## 功能

- 市场摘要与主要指数概览
- 股票列表：关键词搜索、受控排序字段与升降序
- 自选列表：浏览器本地持久化（当前无后端存储）
- 标的详情：`1d`/`1w`/`1m` 三种周期的 ECharts 走势

## 技术栈

| 层次 | 技术 |
| --- | --- |
| 后端 | Go 1.24，标准库 `net/http`，无第三方依赖 |
| 前端 | Vue 3、TypeScript、Vite、Apache ECharts |
| 端到端测试 | Playwright（容器内隔离执行） |
| 部署 | Docker、Docker Compose、Nginx |
| 脚本 | POSIX shell，顶层入口编排单项检查 |

## 目录结构

```text
.
├── cmd/api/                  # Go 服务入口
├── internal/httpapi/         # HTTP 路由、行情接口与测试
├── internal/market/          # 行情领域模型和演示 QuoteProvider
├── web/                      # Vue 前端、API 客户端和 ECharts 图表
├── deploy/                   # Dockerfile、Nginx 与 Compose 配置
├── scripts/                  # 独立检查/开发脚本、公共函数与顶层编排入口
├── docs/                     # 中文规划、规范、运行与迭代记录
├── .github/copilot-instructions.md # AI 协作入口，规范正文仍位于 docs
└── go.mod                    # Go 模块定义
```

## 快速开始

依赖：Docker Engine 与 Docker Compose。

```bash
# 构建并后台启动 API 与 Web 两个容器
./scripts/dev.sh up

# 查看状态与日志
./scripts/dev.sh ps
./scripts/dev.sh logs

# 停止并移除容器
./scripts/dev.sh down
```

- Web 页面：`http://127.0.0.1:8080`（前端通过同源 `/api` 代理访问后端）
- API 服务：`http://127.0.0.1:18080`
- 宿主机端口可通过 `.env` 调整，参考 `.env.example` 中的 `API_HOST_PORT`、`WEB_HOST_PORT`

## API

| 方法与路径 | 用途 |
| --- | --- |
| `GET /healthz` | 健康检查，不依赖外部行情源 |
| `GET /api/v1/market/summary` | 市场摘要与主要指数 |
| `GET /api/v1/stocks?q=&sortBy=&sortOrder=` | 股票列表，搜索长度上限 50 字符，排序字段白名单 |
| `GET /api/v1/stocks/{symbol}` | 单个标的详情 |
| `GET /api/v1/stocks/{symbol}/series?period=1d\|1w\|1m` | 指定周期的走势序列 |

列表以 `{dataStatus, items}` 返回；摘要、报价与走势均标注 `dataStatus: demo`；错误响应包含稳定错误码与中文信息。

## 质量门禁

```bash
./scripts/ci.sh
```

按顺序执行 Shell 静态检查、Go 格式/单测/vet/构建、前端 Prettier/类型检查/生产构建、Docker Compose 双镜像构建、Playwright 端到端测试与审查基线门禁；单项检查位于 `scripts/check-*.sh`。

## 文档

项目需求、架构、规范、质量、运维与迭代记录的唯一入口：[docs/README.md](docs/README.md)。

## 数据与边界

- 全部行情为固定演示样例，仅供界面演示，不用于投资决策。
- 真实行情供应商、数据授权与实时性尚未确认，接入前不引入未授权数据源。
- 自选列表仅存于浏览器本地，清理浏览器数据会丢失。
