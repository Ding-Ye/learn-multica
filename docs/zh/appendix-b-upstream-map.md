# 附录 B — 上游源码地图

一份从本 learn-* 仓库指向上游 `multica-ai/multica` 相关代码块的文件级索引。

## 问题

读完章节后你大概想钻进真实代码。从哪开始？上游是 240K 行，包括 Go server、
TS monorepo、Electron 桌面端和基础设施。大部分都不属于 Agent 编排核心。

## 方案

这份地图。每一行指向：（a）上游文件、（b）最贴近教这个点的章节、（c）这个
文件是干什么的。

## 它是怎么跑起来的

按优先级读。前 ~6 个文件覆盖 ~80% 的"multica 怎么编排 Agent"。

| 上游文件 | 章节 | 它是干嘛的 |
|---|---|---|
| `server/pkg/agent/agent.go` | s01、s04 | Backend 接口、ExecOptions/Session/Message/Result 类型、New() 工厂 |
| `server/pkg/agent/claude.go` | s02、s03 | 参考 Backend：stream-JSON 家族。子进程 + 解析器 |
| `server/pkg/agent/codex.go` | s04 | 第二个 Backend，不同协议家族（app-server） |
| `server/pkg/agent/models.go` | （未涵盖） | token 用量追踪。每个 Backend 都加 |
| `server/pkg/agent/stderr_tail.go` | s02 | stderr 捕获的有界环形缓冲 |
| `server/internal/daemon/daemon.go` | s06（未来） | 守护进程主循环、workspaceState、runtime 注册表 |
| `server/internal/daemon/client.go` | s06（未来） | 守护进程 → 服务器 HTTP 客户端（轮询/注册） |
| `server/internal/realtime/hub.go` | s07（未来） | WebSocket Hub：subscribe/publish/扇出 |
| `server/internal/realtime/broadcaster.go` | s07（未来） | 频道级 pub/sub |
| `server/internal/mention/expand.go` | s09（未来） | `@-mention` 分词与解析 |
| `server/internal/service/autopilot.go` | s10（未来） | 未完成会话的有界重试循环 |
| `server/internal/handler/agent.go` | s08（未来） | Agent 派发 HTTP 路由 |
| `server/internal/handler/daemon_ws.go` | s07（未来） | 守护进程侧 WebSocket endpoint |
| `server/cmd/server/listeners.go` | s_full | 所有东西的接线处 |

## 这一节加了什么

- 我们用代码讲到了 s01–s04；s05–s10 在概念上描述了（见 s_full 和 README 的"未来章节"部分）。每个"未来"章节都有对应的行，指向上游读起的位置。
- 全部映射的表面积约 5K 行 / `server/` 的 128K Go 行。剩下 ~120K 是存储层、鉴权、HTTP 管线、以及 11 个 Backend 变体 —— 生产环境重要，但对于理解**思路**不是关键。

## 动手跑

挑一个"未来章节"行。在编辑器里打开对应上游文件（本地浅克隆如果没清理，
还在 `<workdir>/.learn/upstream/`）。先看顶层 type/struct 声明，再追一个
方法。如果你内化了 s01，5 分钟内应该能在函数签名里认出 Backend 接口。

## 上游源码导读

这份附录**本身就是**上游源码地图。把它当作下一步自学的 TODO 列表。
