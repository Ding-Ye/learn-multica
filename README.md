# learn-multica

> **Build a Multica-style agent-orchestration backend from scratch — one chapter at a time.**
>
> A hands-on, from-zero companion to [multica-ai/multica](https://github.com/multica-ai/multica) — the open-source managed-agents platform that drives Linear-style task management with eleven different CLI coding agents (Claude Code, Codex, Copilot, Cursor, Gemini, Hermes, Kimi, Kiro, OpenCode, OpenClaw, Pi) as first-class assignees.

**Languages**: [English](#) · [中文](README.zh.md)

---

## What you'll build

By the end of the chapters you'll have a small Go module that:

1. Defines a single `Backend` interface that abstracts over many CLI coding agents.
2. Forks a real CLI subprocess and streams its stdout as typed events with bounded stderr capture.
3. Parses line-delimited stream-JSON into typed Messages (text, tool-use, tool-result, thinking, status).
4. Exposes a factory (`agent.New("claude", cfg)`) that returns one of multiple backend implementations behind the same interface.

The integration chapter (`s_full`) traces a single end-to-end user action — "assign issue MUL-42 to @claude" — through every piece, and points to where the additional components (daemon lifecycle, realtime hub, mention expansion, autopilot) live in the upstream.

## Curriculum

| # | Chapter | Teaches | Status |
|---|---|---|---|
| s01 | [Backend interface](docs/en/s01-backend-interface.md) · [中文](docs/zh/s01-backend-interface.md) | Unified Backend / Session / Messages contract | ✅ available |
| s02 | [Subprocess Backend](docs/en/s02-subprocess.md) · [中文](docs/zh/s02-subprocess.md) | Fork a real CLI, pipes, bounded stderr tail | ✅ available |
| s03 | [Stream-JSON parser](docs/en/s03-stream-parser.md) · [中文](docs/zh/s03-stream-parser.md) | Line-delimited JSON → typed Message events | ✅ available |
| s04 | [Multi-backend registry](docs/en/s04-registry.md) · [中文](docs/zh/s04-registry.md) | `New(type, cfg)` factory across 3 backends | ✅ available |
| full | [Integration trace](docs/en/s_full-integration.md) · [中文](docs/zh/s_full-integration.md) | End-to-end: assignment → web update | ✅ available |
| A | [Appendix A — 11 CLI agents](docs/en/appendix-a-cli-agents.md) · [中文](docs/zh/appendix-a-cli-agents.md) | Protocol families and per-agent quick-reference | ✅ available |
| B | [Appendix B — Upstream map](docs/en/appendix-b-upstream-map.md) · [中文](docs/zh/appendix-b-upstream-map.md) | File-by-file index into upstream | ✅ available |

### Future chapters (exercises for the reader)

The integration trace and appendix-b point at the remaining mechanisms.
Each is a self-contained exercise; the upstream files to read are in
Appendix B.

| # | Topic | Upstream entry point |
|---|---|---|
| s05 | Session resume (pin `session_id`, `--resume`) | `server/pkg/agent/claude.go` (system event handling) |
| s06 | Daemon lifecycle / runtime registry | `server/internal/daemon/daemon.go` |
| s07 | Realtime WebSocket hub | `server/internal/realtime/hub.go` |
| s08 | Task assignment / polymorphic assignee | `server/internal/handler/agent.go` |
| s09 | `@-mention` expansion | `server/internal/mention/expand.go` |
| s10 | Autopilot retry loop | `server/internal/service/autopilot.go` |

## Quickstart

```bash
git clone https://github.com/Ding-Ye/learn-multica
cd learn-multica
go test ./...
go run ./agents/s01-backend-interface
go run ./agents/s02-subprocess
go run ./agents/s03-stream-parser
go run ./agents/s04-registry
```

Each chapter is fully self-contained — you can jump in at any session.

## Reading order

For each chapter:

1. **Read the doc** — `docs/en/sNN-*.md` or `docs/zh/sNN-*.md`.
2. **Run the code** — `go run ./agents/sNN-*` and `go test ./agents/sNN-*`.
3. **Read the upstream excerpt** — `upstream-readings/sNN-*.go.md` quotes the real multica source for cross-reference.
4. **Diff against the previous chapter** — the "What changed" section in each doc tells you exactly what's new.

## Why Go?

The upstream multica server is written in Go. Building the learn-X repo
in the same language means every excerpt you read in
`upstream-readings/` is the real thing, not a translation.

## Acknowledgements

- [multica-ai/multica](https://github.com/multica-ai/multica) — the upstream we are learning from. All architectural ideas, type shapes, and design decisions come from there. Upstream commit referenced throughout: `21b49eb59b1b6f327c377c06b29042e55c1344fc`.
- The eleven CLI coding agents whose protocols multica unifies: Claude Code, Codex, GitHub Copilot CLI, Cursor agent, Gemini CLI, Hermes, Kimi, Kiro CLI, OpenCode, OpenClaw, Pi.

## License

This repository: Apache 2.0 (see LICENSE).
Upstream multica: modified Apache 2.0 (commercial use OK with a non-competing-product clause). Quoted excerpts are used under fair use for educational commentary.
