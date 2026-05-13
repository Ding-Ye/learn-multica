# Appendix A — The 11 CLI agent landscape

Multica supports eleven distinct CLI coding agents through a single
`Backend` interface. Understanding what those agents *are* and how their
subprocess protocols differ is the load-bearing non-code knowledge for
the whole project.

## Problem

The Backend interface (s01) hides everything. From `agent.New()`'s
perspective, "claude" and "kimi" are just two strings. But each one
spawns a different binary, with different CLI flags, talking a
different wire protocol. If you want to *add* a backend — or debug why
one stalled — you need to understand what's actually different.

## Solution

A protocol-family classification + a per-agent quick-reference.

## How it works — the three protocol families

### Family 1: stream-JSON (line-delimited, one event per line)

```
{"type":"system","session_id":"..."}
{"type":"assistant","message":{"content":[...]}}
{"type":"user","message":{"content":[{"type":"tool_result", ...}]}}
{"type":"result","result":"...","is_error":false}
```

Agents in this family: **`claude`**, **`cursor`**, **`gemini`**.

Each line is a complete JSON object with a `type` field. The Backend's
parser switches on `type` and dispatches to typed Messages — exactly
what s03 demonstrates.

### Family 2: ACP (Agent Client Protocol)

ACP is a binary-ish JSON-RPC protocol from Anthropic's `agent-client`
spec. Bidirectional: the host sends commands, the agent sends responses
and intermediate events. More complex than stream-JSON because the
event ordering depends on the host's requests.

Agents in this family: **`hermes`**, **`kimi`**, **`kiro`**.

### Family 3: line-delimited JSON (similar to stream-JSON but bespoke per agent)

Each agent in this family ships its own event schema. Some are close to
stream-JSON; others (like `codex app-server`) speak a more
session-oriented protocol where the daemon plays the role of client.

Agents in this family: **`codex`**, **`copilot`**, **`opencode`**,
**`openclaw`**, **`pi`**.

## What changed — per-agent reference

| Agent | Binary | Mode | --resume support | MCP config | Notes |
|---|---|---|---|---|---|
| claude | `claude` | `--output-format stream-json` | `--resume <id>` | `--mcp-config <file>` | Reference implementation for stream-JSON family. |
| cursor | `cursor-agent` | `--stream-json` | via `--session-id` | via env var | Cursor IDE's headless agent. |
| gemini | `gemini` | `--stream-json` | `--resume <id>` | no MCP | Google's Gemini CLI. |
| codex | `codex` | `codex app-server` subcommand | session-RPC | no MCP | OpenAI Codex; speaks app-server protocol. |
| copilot | `copilot` | `--json` | session-RPC | no MCP | GitHub Copilot CLI. |
| opencode | `opencode` | `opencode run --json` | none (always new) | yes | sst's OpenCode. |
| openclaw | `openclaw` | `agent --json` | `--session <id>` | yes | OpenClaw CLI. |
| pi | `pi` | `--json` (mode label) | none | no | Pi CLI. |
| hermes | `hermes` | `acp` mode | via ACP message | n/a | NousResearch's Hermes-agent. |
| kimi | `kimi` | `acp` mode | via ACP message | n/a | Moonshot's Kimi CLI. |
| kiro | `kiro-cli` | `acp` mode | via ACP message | n/a | Kiro CLI. |

The launch-header strings come straight from upstream
`server/pkg/agent/agent.go::launchHeaders`.

## Try it — minimal protocol probes

If you want to feel each protocol family, run these locally (you need
the CLIs installed):

```bash
# Family 1: stream-JSON — one JSON object per line
claude -p "say hello" --output-format stream-json

# Family 3: codex app-server (note this stays alive expecting RPCs)
codex app-server

# Family 2: ACP — you need an ACP client to actually drive it
hermes acp
```

Each one will look very different on stdout. That's the diversity our
Backend interface hides from callers.

## Upstream source reading

Per-protocol-family parsing code lives in these upstream files:

- `server/pkg/agent/claude.go` — stream-JSON family reference (~600 LOC)
- `server/pkg/agent/codex.go` — line-delimited JSON / app-server family (~500 LOC)
- `server/pkg/agent/hermes.go` — ACP family reference (~700 LOC; more state)
- `server/pkg/agent/cursor.go`, `gemini.go` — stream-JSON variants
- `server/pkg/agent/copilot.go`, `opencode.go`, `openclaw.go`, `pi.go` — bespoke JSON variants
- `server/pkg/agent/kimi.go`, `kiro.go` — ACP variants

The shared scaffolding lives in `server/pkg/agent/agent.go` (interface
+ factory) and `server/pkg/agent/models.go` (token usage helpers).
