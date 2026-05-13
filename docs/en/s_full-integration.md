# s_full — Integration trace

Now that we've built `Backend` (s01), `SubprocessBackend` (s02), the
stream-JSON parser (s03), and the multi-backend registry (s04), let's
trace ONE end-to-end user action through the pieces — the way a real
multica request would flow.

## Problem

You can read each chapter in isolation, but at some point the question
is: **how do these compose**? When a user types "assign issue MUL-42 to
@claude and ask them to refactor the auth module" — what happens, step
by step, from keystroke to agent output rendered in the web UI?

## Solution

We don't ship new code for the integration chapter. We trace one path
through everything we already built and explicitly call out what's
**missing** vs. real multica (the parts s05–s10 would teach).

## How it works — the trace

```
  user types in web UI                            (web/, not in this repo)
        |
        v
  POST /api/issues
        |  body = { title, assignee_type: "agent", assignee_agent: "claude", ... }
        |
        v
  HTTP handler                                    (would be s08-task-assignment)
        |  loadIssueForUser → resolve runtime for (workspace, agent="claude")
        |
        v
  Daemon dispatcher                               (would be s06-daemon-lifecycle)
        |  runtime registry lookup → which daemon owns this runtime?
        |
        v
  agent.New("claude", Config{ExecutablePath: "/usr/local/bin/claude"})   ◄── s04
        |
        v
  claudeBackend.Execute(ctx, prompt, ExecOptions{...})                   ◄── s02
        |  exec.CommandContext + pipes + stderrTail
        |
        v
  scanner.Scan() loop                                                    ◄── s03
        |  parse stream-JSON → typed Messages
        |       (text, tool-use, tool-result, thinking, status)
        |
        v
  Hub.Publish(channel="task:MUL-42", msg)         (would be s07-realtime-hub)
        |
        v
  web client (subscribed via WebSocket) renders the message live

  ...

  scanner exits, cmd.Wait() returns
        |
        v
  Result{Status, Output, SessionID, ...}                                 ◄── s01
        |
        v
  Persist to DB; update issue status; if Status=="incomplete":
        |
        v
  Autopilot decides to retry                       (would be s10-autopilot)
        |  Execute(..., ExecOptions{ResumeSessionID: sess.SessionID})    ◄── conceptually s05
        |
        v
  ...the cycle continues until Status=="completed" or attempts exhausted.
```

## What changed

Nothing in the code. This chapter is a **mental model upgrade**: every
component you wrote in s01–s04 has a place in a bigger picture.

## Try it

Read this trace top-to-bottom, then go skim:

- `agent/types.go` — the shared `Backend` / `Session` / `Message`
- `agents/s04-registry/main.go` — see the factory + 3 backends
- `agents/s04-registry/registry_test.go::TestClaudeBackendDrivesStreamJSONEmitter`
  — this single test is essentially a mini integration test for steps 4–6
  of the trace above (factory → fork → stream-JSON parse → Result).

## Deliberate omissions

This learn-* repo is intentionally NOT a full multica reimplementation.
Here's what we left out:

| Topic | Why omitted | Where it lives in upstream |
|---|---|---|
| Authentication / multi-tenant ACL | Boilerplate, not the interesting agent-orchestration parts | `server/internal/auth/` |
| sqlc + Postgres layer | Storage isn't what the Backend interface teaches | `server/pkg/db/`, `server/migrations/` |
| MCP config injection | Adds another temp-file dance on top of subprocess setup; orthogonal | `server/pkg/agent/claude.go::writeMcpConfigToTemp` |
| Token usage tracking | Adds 30 lines to every backend; not the architectural lesson | `server/pkg/agent/models.go::TokenUsage` |
| GitHub repo cache | Concerns the daemon-side workspace, not agents | `server/internal/daemon/repocache/` |
| Electron desktop app | Frontend; we focus on the Go agent layer | `apps/desktop/` |
| 11 individual backends | We covered the pattern with 3 (`echo`/`subproc`/`claude`); the other 10 are variations | `server/pkg/agent/{codex,copilot,cursor,gemini,...}.go` |

## Upstream source reading

The closest upstream equivalent to this whole trace is
`server/cmd/server/listeners.go` — that's where the issue handlers,
the daemon WS endpoint, the hub, and the agent factory are all wired
together. Read it after you've internalized s01–s04 and you'll
recognize every piece.
