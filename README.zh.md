# learn-multica

> **从零开始，按章节亲手搭建一个 Multica 风格的 Agent 编排后端。**
>
> 这是 [multica-ai/multica](https://github.com/multica-ai/multica) 的动手学习仓库 —— 一个开源托管 Agent 平台，用 11 种不同的 CLI 编码 Agent（Claude Code、Codex、Copilot、Cursor、Gemini、Hermes、Kimi、Kiro、OpenCode、OpenClaw、Pi）作为类 Linear 任务管理系统的"一等公民"指派对象。

**语言**：[English](README.md) · [中文](#)

---

## 你会搭出什么

学完十节之后，你会有一个小型 Go 程序，能做到：

1. 用单一 `Backend` 接口抽象多种 CLI 编码 Agent。
2. 拉起真实 CLI 子进程，把它的 stdout 流式转换成类型化事件。
3. 解析行分隔的 stream-JSON。
4. 通过尽早"钉住" upstream 的 session id 来支持 `--resume`。
5. 用工厂模式在多个 Backend 之间切换。
6. 用长跑的守护进程封装 Backend，维护 runtime 注册表。
7. 通过 WebSocket Hub 把会话消息扇出给 web 客户端。
8. 接收 HTTP 任务分配请求，把对 Agent 的指派路由到 runtime 的 Execute()。
9. 解析评论里的 `@agent` 提及，调度新的 Agent 调用。
10. 跑一个 autopilot 循环，决定是否重启未完成的会话。

整合章（`s_full`）会把"把 MUL-42 这条 issue 分配给 @claude"这一个用户动作，逐层追到底。

## 课程目录

| # | 章节 | 教什么 | 状态 |
|---|---|---|---|
| s01 | [Backend 接口](docs/zh/s01-backend-interface.md) | 统一的 Backend / Session / Messages 协议 | ✅ 可用 |
| s02 | 子进程（claude） | 拉起真实 CLI、管道、stderr 尾缓冲 | ⏳ 待补 |
| s03 | Stream-JSON 解析 | 行分隔 JSON → 类型化 Message 事件 | ⏳ 待补 |
| s04 | 会话恢复 | 钉住 session_id + `--resume` | ⏳ 待补 |
| s05 | 多 Backend 注册表 | 工厂模式、3 个 Backend 共用一个接口 | ⏳ 待补 |
| s06 | 守护进程生命周期 | 长跑的 runtime 注册表 | ⏳ 待补 |
| s07 | 实时 Hub | WebSocket 扇出 Message | ⏳ 待补 |
| s08 | 任务分配 | 多态指派 → Execute() | ⏳ 待补 |
| s09 | 提及解析 | `@agent` → 调度 Execute() | ⏳ 待补 |
| s10 | Autopilot | 自动恢复 / 重启循环 | ⏳ 待补 |
| full | 整合追踪 | 端到端"分配 → web 更新" | ⏳ 待补 |
| A | 附录 A —— 11 种 CLI Agent | 跨 Backend 的协议对比 | ⏳ 待补 |
| B | 附录 B —— 上游源码地图 | 按文件索引上游源码 | ⏳ 待补 |

## 快速开始

```bash
git clone https://github.com/Ding-Ye/learn-multica
cd learn-multica
go test ./...
go run ./agents/s01-backend-interface
```

每一节都自包含，可以从任意一节切入。

## 推荐阅读顺序

每一节按这个顺序走：

1. **读文档** —— `docs/zh/sNN-*.md`（或英文版）。
2. **跑代码** —— `go run ./agents/sNN-*` 和 `go test ./agents/sNN-*`。
3. **读上游片段** —— `upstream-readings/sNN-*.go` 引用了真实的 multica 源码做对照。
4. **对比上一节** —— 每篇文档的"这一节加了什么"小节明确说明了 diff。

## 为什么用 Go

上游 multica 服务端就是用 Go 写的。学习仓库也用 Go 意味着 `upstream-readings/` 里你读到的每一段代码都是**原汁原味的真东西**，不是翻译版。

## 致谢

- [multica-ai/multica](https://github.com/multica-ai/multica) —— 学习对象。所有架构思路、类型形状、设计取舍都来自上游。引用的上游 commit：`21b49eb59b1b6f327c377c06b29042e55c1344fc`。
- 11 种 CLI Agent —— Claude Code、Codex、GitHub Copilot CLI、Cursor agent、Gemini CLI、Hermes、Kimi、Kiro CLI、OpenCode、OpenClaw、Pi。

## License

本仓库：Apache 2.0（见 LICENSE）。
上游 multica：modified Apache 2.0（允许商用，含"非竞品"条款）。所有上游片段引用都属于教育性评注，符合合理使用。
