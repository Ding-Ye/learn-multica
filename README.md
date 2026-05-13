# learn-multica

> **Build a Multica-style agent-orchestration backend from scratch — one chapter at a time.**
>
> A hands-on, from-zero companion to [multica-ai/multica](https://github.com/multica-ai/multica) — the open-source managed-agents platform that drives Linear-style task management with eleven different CLI coding agents (Claude Code, Codex, Copilot, Cursor, Gemini, Hermes, Kimi, Kiro, OpenCode, OpenClaw, Pi) as first-class assignees.

**Languages**: [English](#) · [中文](README.zh.md)

---

## What you'll build

By the end of the ten chapters you will have a small Go program that:

1. Defines a single `Backend` interface that abstracts over many CLI coding agents.
2. Spawns a real CLI subprocess and streams its stdout as typed events.
3. Parses line-delimited stream-JSON.
4. Resumes a previous session by pinning the upstream session id early.
5. Switches between multiple backends through a factory.
6. Wraps backends in a long-running daemon process with a runtime registry.
7. Broadcasts session messages to web clients through a WebSocket hub.
8. Accepts an HTTP task assignment to an agent and dispatches Execute() to a runtime.
9. Parses `@agent` mentions in comments and schedules new agent invocations.
10. Runs an autopilot loop that decides whether to relaunch an incomplete session.

The integration chapter (`s_full`) traces a single user action — "assign issue MUL-42 to @claude" — through every layer.

## Curriculum

| # | Chapter | Teaches | Status |
|---|---|---|---|
| s01 | [Backend interface](docs/en/s01-backend-interface.md) | Unified Backend / Session / Messages contract | ✅ available |
| s02 | Subprocess (claude) | Forking a real CLI, pipes, stderr tail | ⏳ pending |
| s03 | Stream-JSON parser | Line-delimited JSON → typed Message events | ⏳ pending |
| s04 | Session resume | Pinning session_id + --resume | ⏳ pending |
| s05 | Multi-backend registry | Factory, 3 backends behind one interface | ⏳ pending |
| s06 | Daemon lifecycle | Long-running runtime registry | ⏳ pending |
| s07 | Realtime hub | WebSocket fan-out of Messages | ⏳ pending |
| s08 | Task assignment | Polymorphic assignee → Execute() | ⏳ pending |
| s09 | Mention expansion | @-mention → scheduled Execute() | ⏳ pending |
| s10 | Autopilot | Autonomous retry / resume loop | ⏳ pending |
| full | Integration trace | End-to-end assignment → web update | ⏳ pending |
| A | Appendix A — 11 CLI agents | Protocol survey across all backends | ⏳ pending |
| B | Appendix B — Upstream map | File-by-file index into upstream | ⏳ pending |

## Quickstart

```bash
git clone https://github.com/Ding-Ye/learn-multica
cd learn-multica
go test ./...
go run ./agents/s01-backend-interface
```

Each chapter is fully self-contained — you can jump in at any session.

## Reading order

For each chapter, the recommended order is:

1. **Read the doc** — `docs/en/sNN-*.md` (or `docs/zh/...`).
2. **Run the code** — `go run ./agents/sNN-*` and `go test ./agents/sNN-*`.
3. **Read the upstream excerpt** — `upstream-readings/sNN-*.go` quotes the real multica source for cross-reference.
4. **Diff against the previous chapter** — the "What changed" section in each doc tells you exactly what's new.

## Why Go?

The upstream multica server is written in Go. Building the learn-X repo in the same language means every excerpt you read in `upstream-readings/` is the real thing, not a translation.

## Acknowledgements

- [multica-ai/multica](https://github.com/multica-ai/multica) — the upstream we are learning from. All architectural ideas, type shapes, and design decisions come from there. Upstream commit: `21b49eb59b1b6f327c377c06b29042e55c1344fc`.
- Every CLI agent in the "11 CLI agents" landscape — Claude Code, Codex, GitHub Copilot CLI, Cursor agent, Gemini CLI, Hermes, Kimi, Kiro CLI, OpenCode, OpenClaw, Pi.

## License

This repository: Apache 2.0 (see LICENSE).
Upstream multica: modified Apache 2.0 (commercial use OK, non-competing-product clause). Quoted excerpts are used under fair use for educational commentary.
