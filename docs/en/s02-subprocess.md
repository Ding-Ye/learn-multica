# s02 — Forking a real CLI

## Problem

In s01 our `EchoBackend` was an in-process actor. That's enough to teach
the channel choreography, but the whole point of multica is that the
actor is an external program — `claude`, `codex`, `copilot`, etc. So:
how do we wrap "spawn a binary, feed it a prompt, stream its output" in
the same `Backend` interface?

A naïve `exec.Command(...).Output()` won't work. Three reasons:

1. The CLI runs for minutes; we need to **stream** stdout, not wait.
2. The CLI can crash; we need stderr **captured for diagnosis** —
   "claude exited: status 3" with no context is useless.
3. The CLI can hang; we need a **deadline** and an escape hatch.

## Solution

A `SubprocessBackend` that:

- Uses `exec.CommandContext(ctx, ...)` so the process dies with the context.
- Sets `cmd.WaitDelay` so a slow shutdown can't strand the goroutine forever.
- Pipes stdout to a goroutine that scans line-by-line and emits each line as a `Message{Type: text}`.
- Pipes stderr to a **bounded `stderrTail`** that keeps only the last N bytes — when the process exits non-zero, the tail goes into `Result.Error`.
- Feeds the prompt to stdin then closes it, so the subprocess sees EOF and exits cleanly.

## How it works

```
   caller
     |
     v
   Execute(ctx, prompt, opts)
     |
     v
   exec.CommandContext(runCtx, program, args...)
     |---------- stdin <-- prompt (then EOF)
     |---------- stdout --> bufio.Scanner --> Messages chan
     |---------- stderr --> stderrTail (bounded)
     v
   cmd.Wait() --> Result{ Status, Output, Error: stderrTail.Tail() }
```

The two goroutines (one feeds stdin, one reads stdout) are bounded by
the same `runCtx`. When `runCtx` is cancelled — either by the caller or
by the deadline expiring — `stdout.Close()` unblocks `scanner.Scan()`
and we cleanly drain.

## What changed

- `EchoBackend` is gone; **`SubprocessBackend`** replaces it.
- New helper type: **`stderrTail`** — a ring buffer that keeps the last
  N bytes of stderr. Without bounded capture, a chatty CLI can leak GB
  of memory before failing.
- We now own OS resources (fds, processes). Every error path must
  cancel and close.

## Try it

```bash
go run ./agents/s02-subprocess
# [text] line one
# [text] line two
# [text] line three
# => status=completed duration=4ms

go test ./agents/s02-subprocess
```

The test suite covers three behaviors that you'd otherwise only learn
from a production incident:

1. **Happy path** — three input lines emit three Messages.
2. **Subprocess failure** — exit code 3 + stderr is captured in
   `Result.Error`.
3. **Bounded tail** — writes exceeding the cap drop from the FRONT, not
   the back.

## Upstream source reading

The shape of this whole chapter mirrors `server/pkg/agent/claude.go`
lines 60–200 in the upstream:

| Our code | Upstream |
|---|---|
| `exec.CommandContext` | `exec.CommandContext` |
| `cmd.WaitDelay = 2s` | `cmd.WaitDelay = 10s` (same idea, larger budget) |
| `stderrTail` | `stderrTail` (server/pkg/agent/stderr_tail.go) |
| `scanner.Scan() → Messages` | `scanner.Scan() → handleAssistant/handleUser/...` |
| `cmd.Wait() → Result` | Same, plus token usage + session_id we haven't introduced yet |

What upstream has that we don't yet:

- **JSON-typed messages** — upstream parses each stdout line as a
  `claudeSDKMessage`, which carries the message type (`assistant`,
  `user`, `system`, `result`, `log`). We just dump each line as a
  text Message. **s03 fixes this.**
- **Session id pinning** — the first `system` event carries a
  `session_id`. We ignore it. **s04 fixes this.**

See `upstream-readings/s02-subprocess.go.md` for an annotated excerpt.
