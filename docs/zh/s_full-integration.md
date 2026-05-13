# s_full — 端到端追踪

我们已经搭好了 `Backend`（s01）、`SubprocessBackend`（s02）、stream-JSON
解析器（s03）和多 Backend 注册表（s04）。现在把一个真实用户动作从头到尾
穿一遍 —— 就像真实 multica 请求那样流过整个管线。

## 问题

每一节单独读没问题，但终归要回答：**它们怎么组装起来？**当用户敲下
"把 issue MUL-42 分配给 @claude，让他重构 auth 模块"时，从按键到 Agent
输出渲染到 web UI，到底发生了什么？

## 方案

这一章不写新代码。我们沿着一条路径穿过已有的组件，并明确指出**相对于
真实 multica 还缺什么**（那些是 s05–s10 才会教的）。

## 它是怎么跑起来的 —— 追踪

```
  用户在 web UI 输入                              （web/，不在本仓库）
        |
        v
  POST /api/issues
        |  body = { title, assignee_type: "agent", assignee_agent: "claude", ... }
        |
        v
  HTTP handler                                    （会是 s08-task-assignment）
        |  loadIssueForUser → 查找 (workspace, agent="claude") 的 runtime
        |
        v
  Daemon dispatcher                               （会是 s06-daemon-lifecycle）
        |  runtime 注册表查找 → 哪个守护进程拥有这个 runtime？
        |
        v
  agent.New("claude", Config{ExecutablePath: "/usr/local/bin/claude"})   ◄── s04
        |
        v
  claudeBackend.Execute(ctx, prompt, ExecOptions{...})                   ◄── s02
        |  exec.CommandContext + 管道 + stderrTail
        |
        v
  scanner.Scan() 循环                                                    ◄── s03
        |  解析 stream-JSON → 类型化 Message
        |       （text、tool-use、tool-result、thinking、status）
        |
        v
  Hub.Publish(channel="task:MUL-42", msg)         （会是 s07-realtime-hub）
        |
        v
  web 客户端（订阅了 WebSocket）实时渲染消息

  ...

  scanner 退出，cmd.Wait() 返回
        |
        v
  Result{Status, Output, SessionID, ...}                                 ◄── s01
        |
        v
  存入数据库；更新 issue 状态；如果 Status=="incomplete"：
        |
        v
  Autopilot 决定是否重试                          （会是 s10-autopilot）
        |  Execute(..., ExecOptions{ResumeSessionID: sess.SessionID})    ◄── 概念上 s05
        |
        v
  ...循环往复，直到 Status=="completed" 或重试次数耗尽。
```

## 这一节加了什么

代码层面什么都没加。这一章是**心智模型升级**：你在 s01–s04 写的每一个
组件，在更大的图景里都找到了位置。

## 动手跑

从上往下读一遍这个 trace，然后扫一眼：

- `agent/types.go` —— 共享的 `Backend` / `Session` / `Message`。
- `agents/s04-registry/main.go` —— 看工厂 + 3 个 Backend。
- `agents/s04-registry/registry_test.go::TestClaudeBackendDrivesStreamJSONEmitter` —— 这一个测试本质上就是 trace 步骤 4–6 的迷你集成（工厂 → fork → stream-JSON 解析 → Result）。

## 故意省略的部分

本 learn-* 仓库**故意不**追求完整复刻 multica。下面是我们省掉的部分：

| 主题 | 为什么省 | 上游对应位置 |
|---|---|---|
| 鉴权 / 多租户 ACL | 样板代码，不是 Agent 编排的有趣部分 | `server/internal/auth/` |
| sqlc + Postgres 层 | 存储不是 Backend 接口要教的东西 | `server/pkg/db/`、`server/migrations/` |
| MCP 配置注入 | 给子进程启动再叠一层临时文件舞蹈；正交问题 | `server/pkg/agent/claude.go::writeMcpConfigToTemp` |
| token 用量追踪 | 给每个 Backend 加 30 行，不是架构层面的教点 | `server/pkg/agent/models.go::TokenUsage` |
| GitHub repo 缓存 | 涉及守护进程侧的工作区，跟 Agent 无关 | `server/internal/daemon/repocache/` |
| Electron 桌面端 | 前端；我们专注 Go Agent 层 | `apps/desktop/` |
| 11 个具体 Backend | 我们已经用 3 个（`echo`/`subproc`/`claude`）讲清楚了模式，剩下 10 个是变体 | `server/pkg/agent/{codex,copilot,cursor,gemini,...}.go` |

## 上游源码导读

这一整条 trace 在上游最接近的对应是 `server/cmd/server/listeners.go` ——
issue handler、守护进程 WS endpoint、Hub、Agent 工厂全在那里连线。等你
内化了 s01–s04 再去读它，你会认出每一块。
