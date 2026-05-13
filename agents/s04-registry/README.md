# s04 — Multi-backend registry

Three Backend implementations behind one `New(type, cfg) (Backend, error)`
factory. Adding a twelfth backend means one new struct + one `case` —
no caller change.

## Run

```bash
go run ./agents/s04-registry
go test ./agents/s04-registry
```

## Δ from s03

- We have **three** Backends now: `echo`, `subproc`, `claude`. Each
  builds on prior chapters' patterns (s01 / s02 / s02+s03 respectively).
- `New(agentType, cfg)` factory exposes them — the single switch is
  the only place the codebase knows about specific backends.
- The smoke test for the claude backend uses a **shell script** that
  emits a canned stream-JSON transcript, so the test doesn't require a
  real `claude` CLI to pass.
