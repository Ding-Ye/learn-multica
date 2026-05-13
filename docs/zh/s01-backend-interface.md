# s01 — Backend 接口

## 问题

Multica 同时驱动 **11 种** 不同的 CLI 编码 Agent —— `claude`、`codex`、
`copilot`、`cursor`、`gemini`、`hermes`、`kimi`、`kiro`、`opencode`、
`openclaw`、`pi`。每一种的子进程协议都略有不同。一个糟糕的设计会让这些
差异渗透到每个调用点：issue 分配代码、@提及解析器、autopilot —— 它们
都得知道自己是在和 claude 还是 codex 通话。

这没法扩展。新增第 12 种 Agent 就得改全系统每一个调用点。

## 方案

一个 Go 接口，叫 `Backend`：

```go
type Backend interface {
    Execute(ctx context.Context, prompt string, opts ExecOptions) (*Session, error)
}
```

每种 CLI Agent 都实现它。每个调用方都只面向它。Agent 之间的差异**全部**
被关在各自 Backend 实现的内部。

## 它是怎么跑起来的

`Session` 是调用方拿到的"正在执行中"的句柄。它暴露**两个 channel**：

```
        +-------------------+
        |  Backend.Execute  |
        +-------------------+
                  |
                  v
        +-------------------+
        |     Session       |
        |   Messages chan   |  --->  流式事件
        |   Result   chan   |  --->  唯一的最终结果
        +-------------------+
```

- `Messages` —— Agent 工作时不断推送的 `Message`（文本增量、工具调用、状态
  变更）。Agent 不再发事件时 channel 关闭。
- `Result` —— 接收**恰好一个** `Result`（最终状态、完整输出、token 用量），
  然后关闭。

这种拆分很关键。Agent 还在跑的时候你想**展示**它在做什么 —— 那是
`Messages`。它跑完了你想要**结果** —— 那是 `Result`。混在一起的话调用方
就得在自己的渲染循环里判断"这是最后一个事件吗"，这是不必要的复杂度。

## 这一节加了什么（对比"什么都没有"，这是第一节）

我们在 `agent/types.go` 定义了所有后续章节共享的类型：

- `Backend` 接口
- `ExecOptions`（Cwd、Model、Timeout、ResumeSessionID …）
- `Session`（Messages + Result 两条 channel）
- `Message`（Type、Content、Tool、CallID、Status、SessionID）
- `Result`（Status、Output、Error、DurationMs、SessionID）

以及一个具体 Backend：`EchoBackend`，它发出 3 条硬编码消息然后完成。没有
子进程、没有 JSON 解析 —— 只有 channel 的编排。

## 动手跑

```bash
go run ./agents/s01-backend-interface
# [status] status=starting session=echo-session-001
# [text] echo: hello multica
# [text] (end)
# => status=completed duration=0ms session=echo-session-001

go test ./agents/s01-backend-interface
```

注意**第一条消息是 `status` 类型，且带 `SessionID`**。这不是随便定的 ——
它让调用方能在最早的瞬间"钉住"session id，这样即使流后面挂了，调用方
也还知道之后用什么 id 去 `--resume`。我们在 s04 会回到这一点。

## 上游源码导读

`Backend` / `Session` / `Message` / `Result` 的形状来自
[`server/pkg/agent/agent.go`](https://github.com/multica-ai/multica/blob/21b49eb59b1b6f327c377c06b29042e55c1344fc/server/pkg/agent/agent.go)。
对照：

| 我们的类型 | 上游 | 备注 |
|---|---|---|
| `Backend` | `Backend` | 完全一致 |
| `ExecOptions` | `ExecOptions` | 我们省了 `McpConfig`、`SemanticInactivityTimeout`、`ExtraArgs`（后续章节涉及或省略） |
| `Session.Messages` | `Session.Messages` | 同一思路 |
| `Session.Result` | `Session.Result` | 同一思路 |
| `MessageType` 常量 | 同名 | `MessageLog` / `MessageError` 之后再补 |

参见 `upstream-readings/s01-agent-interface.go`，那是上游对应片段的注解版。
