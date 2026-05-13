# Appendix B — Upstream source map

A file-by-file index from this learn-* repo into the relevant chunks of
the upstream `multica-ai/multica` codebase.

## Problem

After reading the chapters, you'll want to dive into the real thing.
Where do you start? The upstream is 240K LOC across a Go server, a TS
monorepo, an Electron app, and infrastructure. Most of it isn't
relevant to the agent-orchestration core.

## Solution

This map. Each row points to (a) the upstream file, (b) the chapter
that most closely teaches the idea, and (c) what the file is for.

## How it works

Read in priority order. The first ~6 files give you ~80% of the
"how does multica orchestrate agents" picture.

| Upstream file | Chapter | What it is |
|---|---|---|
| `server/pkg/agent/agent.go` | s01, s04 | Backend interface, ExecOptions/Session/Message/Result types, New() factory. |
| `server/pkg/agent/claude.go` | s02, s03 | Reference Backend: stream-JSON family. Subprocess + parser. |
| `server/pkg/agent/codex.go` | s04 | Second Backend, different protocol family (app-server). |
| `server/pkg/agent/models.go` | (not yet) | Token usage tracking. Added to every backend. |
| `server/pkg/agent/stderr_tail.go` | s02 | Bounded ring buffer for stderr capture. |
| `server/internal/daemon/daemon.go` | s06 (future) | Daemon main loop, workspaceState, runtime registry. |
| `server/internal/daemon/client.go` | s06 (future) | Daemon → server HTTP client (poll/register). |
| `server/internal/realtime/hub.go` | s07 (future) | WebSocket hub: subscribe/publish/fan-out. |
| `server/internal/realtime/broadcaster.go` | s07 (future) | Per-channel pub/sub. |
| `server/internal/mention/expand.go` | s09 (future) | `@-mention` tokenizer and expander. |
| `server/internal/service/autopilot.go` | s10 (future) | Bounded retry loop for incomplete sessions. |
| `server/internal/handler/agent.go` | s08 (future) | HTTP routes for agent dispatch. |
| `server/internal/handler/daemon_ws.go` | s07 (future) | Daemon-side WebSocket endpoint. |
| `server/cmd/server/listeners.go` | s_full | Wiring point where everything plugs in. |

## What changed

- We covered s01–s04 in code; s05–s10 we describe in concept (see
  s_full and the README "Future chapters" section). Each "future"
  chapter has a row above pointing to where in upstream you'd start
  reading.
- The total mapped surface is roughly 5K LOC out of 128K Go LOC in
  `server/`. The other ~120K is the storage layer, auth, HTTP plumbing,
  and the eleven backend variants — important in production, less so
  for understanding the *idea*.

## Try it

Pick one of the "future chapter" rows. Open the upstream file
in your editor (the local shallow clone is preserved at
`<workdir>/.learn/upstream/` if you haven't cleaned it up). Read the
top-level type/struct declarations first, then trace one method. You
should be able to recognize the Backend interface in the function
signatures within ~5 minutes if you've internalized s01.

## Upstream source reading

This appendix *is* the upstream source map. Use it as the
TODO list for further self-study.
