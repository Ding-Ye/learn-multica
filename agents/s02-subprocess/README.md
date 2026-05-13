# s02 — Subprocess Backend

The first real Backend. Instead of emitting hard-coded messages like
EchoBackend, this one **forks a real binary** and reads its stdout.

We use `cat` as the stand-in CLI so the tests don't need a real
coding-agent installed. The shape — `exec.CommandContext`, stdout
piping, bounded stderr tail, deferred cancel — is identical to upstream
multica's claude/codex backends.

## Run

```bash
go run ./agents/s02-subprocess
go test ./agents/s02-subprocess
```

## Δ from s01

- `EchoBackend` is gone; `SubprocessBackend` replaces it.
- We deal with real OS resources (fds, processes) — every code path
  must `cancel()` the context and close the pipes.
- Stderr is captured to a `stderrTail` (bounded ring buffer). On
  failure, the last 4KB is included in `Result.Error` — without this,
  "claude exited: status 3" is uninformative.
