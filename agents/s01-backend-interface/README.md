# s01 — Backend interface

The first chapter has no real subprocess. We define the contract every
later backend (claude, codex, copilot, ...) will satisfy, and provide a
trivial `EchoBackend` to prove the contract is callable.

## Run

```bash
go run ./agents/s01-backend-interface
go test ./agents/s01-backend-interface
```

## Key idea

A `Backend.Execute()` returns a `Session` with **two** channels:

- `Messages <-chan Message` — streaming events while the agent works.
- `Result <-chan Result` — exactly one final outcome, then closed.

Caller pattern is always the same:

```go
sess, _ := backend.Execute(ctx, prompt, opts)
for msg := range sess.Messages {
    // render
}
r := <-sess.Result
```

This shape is taken directly from `server/pkg/agent/agent.go` in upstream
multica. Read the docs/ chapter for the full walk-through.
