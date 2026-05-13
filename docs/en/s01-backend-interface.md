# s01 — Backend interface

## Problem

Multica drives **eleven** different CLI coding agents — `claude`, `codex`,
`copilot`, `cursor`, `gemini`, `hermes`, `kimi`, `kiro`, `opencode`,
`openclaw`, `pi`. Each one speaks a slightly different subprocess
protocol. A naive design would let those differences leak into every
caller: the issue-assignment code, the mention expander, the autopilot —
they'd all have to know whether they're talking to claude or codex.

That doesn't scale. Adding a twelfth agent would mean touching every
caller in the system.

## Solution

A single Go interface called `Backend`:

```go
type Backend interface {
    Execute(ctx context.Context, prompt string, opts ExecOptions) (*Session, error)
}
```

Every CLI agent implements it. Every caller talks to it. The differences
between agents live exclusively *inside* each Backend implementation.

## How it works

A `Session` is the caller's handle on a running execution. It exposes
**two channels**:

```
        +-------------------+
        |  Backend.Execute  |
        +-------------------+
                  |
                  v
        +-------------------+
        |     Session       |
        |   Messages chan   |  --->  streaming events
        |   Result   chan   |  --->  exactly one final outcome
        +-------------------+
```

- `Messages` — emits zero-or-more `Message` events as the agent works
  (text deltas, tool calls, status updates). Closed when the agent stops
  emitting.
- `Result` — receives exactly one `Result` value (final status, full
  output, token usage), then closes.

This split matters. While the agent is running you want to *show* what
it's doing — that's `Messages`. Once it's done you want the *outcome* —
that's `Result`. Conflating them forces callers to switch on
"is-this-the-last-event-or-not" inside their render loop.

## What changed (vs. nothing — this is chapter 1)

We defined the shared types in `agent/types.go`:

- `Backend` interface
- `ExecOptions` (Cwd, Model, Timeout, ResumeSessionID, ...)
- `Session` (Messages + Result channels)
- `Message` (Type, Content, Tool, CallID, Status, SessionID)
- `Result` (Status, Output, Error, DurationMs, SessionID)

And one concrete Backend: `EchoBackend`, which emits a hard-coded
sequence of three messages then completes. No subprocess, no JSON
parsing — just the channel choreography.

## Try it

```bash
go run ./agents/s01-backend-interface
# [status] status=starting session=echo-session-001
# [text] echo: hello multica
# [text] (end)
# => status=completed duration=0ms session=echo-session-001

go test ./agents/s01-backend-interface
```

Notice the **first message is a `status` carrying a `SessionID`**. That's
not arbitrary — it lets the caller "pin" the session id immediately, so
even if the rest of the stream crashes the caller still knows what
session to `--resume` later. We come back to this in s04.

## Upstream source reading

The shape of `Backend`/`Session`/`Message`/`Result` comes from
[`server/pkg/agent/agent.go`](https://github.com/multica-ai/multica/blob/21b49eb59b1b6f327c377c06b29042e55c1344fc/server/pkg/agent/agent.go).
Compare:

| Our types | Upstream | Notes |
|---|---|---|
| `Backend` | `Backend` | Identical. |
| `ExecOptions` | `ExecOptions` | We omit `McpConfig`, `SemanticInactivityTimeout`, `ExtraArgs` (covered later or never needed for teaching). |
| `Session.Messages` | `Session.Messages` | Same idea. |
| `Session.Result` | `Session.Result` | Same idea. |
| `MessageType` constants | Same names | We add `MessageLog`/`MessageError` later when they become relevant. |

See `upstream-readings/s01-agent-interface.go` for an annotated copy of
the relevant snippet.
