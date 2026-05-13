# learn-multica

> **从零开始，按章节亲手搭建一个 Multica 风格的 Agent 编排后端。**
>
> 这是 [multica-ai/multica](https://github.com/multica-ai/multica) 的动手学习仓库 —— 一个开源托管 Agent 平台，把 11 种 CLI 编码 Agent（Claude Code、Codex、Copilot、Cursor、Gemini、Hermes、Kimi、Kiro、OpenCode、OpenClaw、Pi）作为类 Linear 任务管理系统的"一等公民"指派对象。

**语言**：[English](README.md) · [中文](#)

---

## 你会搭出什么

学完章节后你会有一个小型 Go 模块，能做到：

1. 用单一 `Backend` 接口抽象多种 CLI 编码 Agent。
2. 拉起真实 CLI 子进程，把它的 stdout 流式转换成类型化事件，stderr 用有界缓冲捕获。
3. 把行分隔的 stream-JSON 解析成类型化 Message（text、tool-use、tool-result、thinking、status）。
4. 通过工厂（`agent.New("claude", cfg)`）在同一接口背后切换多种 Backend 实现。

整合章（`s_full`）追踪一个端到端用户动作 —— "把 issue MUL-42 分配给 @claude" —— 走过每一块，并指出剩余组件（守护进程生命周期、实时 Hub、@提及解析、autopilot）在上游的位置。

## 课程目录

| # | 章节 | 教什么 | 状态 |
|---|---|---|---|
| s01 | [Backend 接口](docs/zh/s01-backend-interface.md) · [English](docs/en/s01-backend-interface.md) | 统一的 Backend / Session / Messages 协议 | ✅ 可用 |
| s02 | [子进程 Backend](docs/zh/s02-subprocess.md) · [English](docs/en/s02-subprocess.md) | 拉真实 CLI、管道、有界 stderr 尾缓冲 | ✅ 可用 |
| s03 | [Stream-JSON 解析](docs/zh/s03-stream-parser.md) · [English](docs/en/s03-stream-parser.md) | 行分隔 JSON → 类型化 Message 事件 | ✅ 可用 |
| s04 | [多 Backend 注册表](docs/zh/s04-registry.md) · [English](docs/en/s04-registry.md) | `New(type, cfg)` 工厂 + 3 个 Backend | ✅ 可用 |
| full | [整合追踪](docs/zh/s_full-integration.md) · [English](docs/en/s_full-integration.md) | 端到端：分配 → web 更新 | ✅ 可用 |
| A | [附录 A — 11 种 CLI Agent](docs/zh/appendix-a-cli-agents.md) · [English](docs/en/appendix-a-cli-agents.md) | 协议家族与各 Agent 速查 | ✅ 可用 |
| B | [附录 B — 上游源码地图](docs/zh/appendix-b-upstream-map.md) · [English](docs/en/appendix-b-upstream-map.md) | 上游文件级索引 | ✅ 可用 |

### 未来章节（留给读者的练习）

整合追踪和附录 B 指向剩余机制。每一个都是自包含的练习；上游入口文件在附录 B。

| # | 主题 | 上游入口 |
|---|---|---|
| s05 | 会话恢复（钉 `session_id`、`--resume`） | `server/pkg/agent/claude.go`（system 事件处理） |
| s06 | 守护进程生命周期 / runtime 注册表 | `server/internal/daemon/daemon.go` |
| s07 | 实时 WebSocket Hub | `server/internal/realtime/hub.go` |
| s08 | 任务分配 / 多态指派 | `server/internal/handler/agent.go` |
| s09 | `@-mention` 解析 | `server/internal/mention/expand.go` |
| s10 | Autopilot 重试循环 | `server/internal/service/autopilot.go` |

## 快速开始

```bash
git clone https://github.com/Ding-Ye/learn-multica
cd learn-multica
go test ./...
go run ./agents/s01-backend-interface
go run ./agents/s02-subprocess
go run ./agents/s03-stream-parser
go run ./agents/s04-registry
```

每一节都自包含，可以从任意一节切入。

## 推荐阅读顺序

每一节按这个顺序走：

1. **读文档** —— `docs/zh/sNN-*.md` 或 `docs/en/sNN-*.md`。
2. **跑代码** —— `go run ./agents/sNN-*` 和 `go test ./agents/sNN-*`。
3. **读上游片段** —— `upstream-readings/sNN-*.go.md` 引用真实 multica 源码做对照。
4. **对比上一节** —— 每篇文档的"这一节加了什么"小节明确说明 diff。

## 为什么用 Go

上游 multica 服务端就是用 Go 写的。学习仓库也用 Go 意味着 `upstream-readings/` 里你读到的每一段代码都是**原汁原味**，不是翻译版。

## 致谢

- [multica-ai/multica](https://github.com/multica-ai/multica) —— 学习对象。所有架构思路、类型形状、设计取舍都来自上游。引用的上游 commit：`21b49eb59b1b6f327c377c06b29042e55c1344fc`。
- 11 种 CLI Agent —— Claude Code、Codex、GitHub Copilot CLI、Cursor agent、Gemini CLI、Hermes、Kimi、Kiro CLI、OpenCode、OpenClaw、Pi。

## License

本仓库：Apache 2.0（见 LICENSE）。
上游 multica：modified Apache 2.0（允许商用，含"非竞品"条款）。所有上游片段都属于教育性评注，符合合理使用。
