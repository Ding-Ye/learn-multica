# 附录 A — 11 种 CLI Agent 全景

Multica 用一个 `Backend` 接口支撑 11 种不同的 CLI 编码 Agent。理解它们
**是什么**、子进程协议怎么不同 —— 这是整个项目里最关键的非代码知识。

## 问题

Backend 接口（s01）把一切都藏起来了。从 `agent.New()` 的视角看，`"claude"`
和 `"kimi"` 不过是两个字符串。但每一个都拉起不同的二进制，带不同的 CLI
flag，讲不同的协议。要*新增*一个 Backend，或调试一个卡死的 Backend，
你必须搞懂它们真正的差异。

## 方案

按协议家族分类 + 每个 Agent 一条速查。

## 它是怎么跑起来的 —— 三大协议家族

### 家族 1：stream-JSON（行分隔，一行一事件）

```
{"type":"system","session_id":"..."}
{"type":"assistant","message":{"content":[...]}}
{"type":"user","message":{"content":[{"type":"tool_result", ...}]}}
{"type":"result","result":"...","is_error":false}
```

成员：**`claude`**、**`cursor`**、**`gemini`**。

每行都是一个完整 JSON 对象，带 `type` 字段。Backend 的 parser 按 `type`
分发到类型化 Messages —— 正是 s03 教的内容。

### 家族 2：ACP（Agent Client Protocol）

ACP 是 Anthropic `agent-client` 规范定义的近乎二进制的 JSON-RPC 协议。
**双向**：宿主发指令，Agent 发响应和中间事件。比 stream-JSON 复杂，因为
事件顺序取决于宿主的请求时序。

成员：**`hermes`**、**`kimi`**、**`kiro`**。

### 家族 3：行分隔 JSON（类似 stream-JSON 但每家自定）

每个 Agent 都自带 schema。有的接近 stream-JSON；有的（比如 `codex
app-server`）讲偏会话式的协议，守护进程更像客户端。

成员：**`codex`**、**`copilot`**、**`opencode`**、**`openclaw`**、**`pi`**。

## 这一节加了什么 —— Agent 速查

| Agent | 二进制 | 模式 | --resume 支持 | MCP 配置 | 备注 |
|---|---|---|---|---|---|
| claude | `claude` | `--output-format stream-json` | `--resume <id>` | `--mcp-config <file>` | stream-JSON 家族的参考实现 |
| cursor | `cursor-agent` | `--stream-json` | 通过 `--session-id` | 通过环境变量 | Cursor IDE 的 headless agent |
| gemini | `gemini` | `--stream-json` | `--resume <id>` | 无 MCP | Google Gemini CLI |
| codex | `codex` | `codex app-server` 子命令 | session-RPC | 无 MCP | OpenAI Codex，讲 app-server 协议 |
| copilot | `copilot` | `--json` | session-RPC | 无 MCP | GitHub Copilot CLI |
| opencode | `opencode` | `opencode run --json` | 无（每次新会话） | 有 | sst 的 OpenCode |
| openclaw | `openclaw` | `agent --json` | `--session <id>` | 有 | OpenClaw CLI |
| pi | `pi` | `--json`（模式标签） | 无 | 无 | Pi CLI |
| hermes | `hermes` | `acp` 模式 | 通过 ACP 消息 | n/a | NousResearch 的 Hermes-agent |
| kimi | `kimi` | `acp` 模式 | 通过 ACP 消息 | n/a | Moonshot Kimi CLI |
| kiro | `kiro-cli` | `acp` 模式 | 通过 ACP 消息 | n/a | Kiro CLI |

启动头字符串直接来自上游 `server/pkg/agent/agent.go::launchHeaders`。

## 动手跑 —— 最小协议探针

想亲手感受三大家族，跑下面这些（需要装对应 CLI）：

```bash
# 家族 1：stream-JSON —— 一行一个 JSON
claude -p "say hello" --output-format stream-json

# 家族 3：codex app-server（注意它会持续 alive，等 RPC）
codex app-server

# 家族 2：ACP —— 真正驱动它需要 ACP 客户端
hermes acp
```

它们在 stdout 上的样子完全不同。这就是 Backend 接口对调用方隐藏的多样性。

## 上游源码导读

各协议家族的解析代码在这些上游文件：

- `server/pkg/agent/claude.go` —— stream-JSON 家族参考（约 600 行）
- `server/pkg/agent/codex.go` —— 行分隔 JSON / app-server 家族（约 500 行）
- `server/pkg/agent/hermes.go` —— ACP 家族参考（约 700 行；状态更多）
- `server/pkg/agent/cursor.go`、`gemini.go` —— stream-JSON 变体
- `server/pkg/agent/copilot.go`、`opencode.go`、`openclaw.go`、`pi.go` —— 自定 JSON 变体
- `server/pkg/agent/kimi.go`、`kiro.go` —— ACP 变体

共享脚手架在 `server/pkg/agent/agent.go`（接口 + 工厂）和
`server/pkg/agent/models.go`（token 用量辅助）。
