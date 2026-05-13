# s04 — Multi-backend registry

## Problem

We now have two ways to satisfy `Backend`: an in-process echo (s01) and
a subprocess wrapper (s02) — plus a JSON parser that turns a subprocess
into a typed-event stream (s03). The real multica has **eleven**:
`claude`, `codex`, `copilot`, `cursor`, `gemini`, `hermes`, `kimi`,
`kiro`, `opencode`, `openclaw`, `pi`. Every caller in multica that
schedules an Execute() — the daemon, the autopilot, the mention
expander, the HTTP handler — needs to *not* care which specific backend
it gets.

We need a single entry point: "give me the backend for agent type X."

## Solution

```go
b, err := agent.New("claude", agent.Config{ExecutablePath: "/usr/local/bin/claude"})
```

`New(agentType, cfg) (Backend, error)` is a factory. It switches on the
type string and returns the right concrete struct, all behind the
`Backend` interface. Unknown types are an explicit error — not a silent
fallback to a default — so a typo can't accidentally route work to the
wrong agent.

## How it works

```
                      +---------+
   caller -- New("X") | switch  |--> echoBackend     (in-process)
                      |  on X   |--> subprocBackend  (fork CLI, line-by-line)
                      +---------+--> claudeBackend   (fork + stream-JSON parse)
                      |
                      v
              Backend interface
                      |
                      v
              caller.Execute(ctx, prompt, opts)
```

The factory is the *only* place that knows the names. Adding a twelfth
backend means:

1. Write a new file `mybackend.go` with one struct implementing `Execute`.
2. Add `case "mybackend": return &mybackendBackend{cfg: cfg}, nil`.

That's it. No caller change anywhere in the rest of the system.

## What changed

- Three concrete backends now coexist in one chapter. `echoBackend`,
  `subprocBackend`, and `claudeBackend`. The first two are pared-down
  versions of s01/s02; `claudeBackend` is s02 + s03 fused together.
- A new `Config` struct: `ExecutablePath` + `Env`. Each backend uses
  what it needs and ignores what it doesn't.
- The test suite proves the **contract**: any backend, regardless of
  which one, ends with `Result.Status == "completed"`. Specific outputs
  differ; the shape doesn't.
- A real-world smoke test for the claude backend uses a **shell script
  that prints canned stream-JSON** as a fake `claude` binary. This is
  the same technique you'd use to test a multica backend in CI.

## Try it

```bash
go run ./agents/s04-registry
# --- backend: echo ---
#   [status]
#   [text] echo: ping
#   => status=completed output="echo: ping"
#
# --- backend: subproc ---
#   [text] ping
#   => status=completed output="ping\n"

go test ./agents/s04-registry
```

The third test creates a temporary shell script:

```sh
#!/bin/sh
cat <<'EOF'
{"type":"system","session_id":"sess-x"}
{"type":"assistant","message":{"content":[{"type":"text","text":"hi from fake claude"}]}}
{"type":"result","session_id":"sess-x","result":"hi from fake claude"}
EOF
```

…and drives `New("claude", Config{ExecutablePath: script})` against it.
You get the full end-to-end behavior (subprocess fork + stream-JSON
parse + canonical result) without needing the real claude installed.

## Upstream source reading

`server/pkg/agent/agent.go:99-130` is the factory. Each of the eleven
backends lives in its own file:

- `claude.go` — `--output-format stream-json`
- `codex.go` — `codex app-server` (different protocol entirely)
- `copilot.go` — GitHub Copilot CLI
- `cursor.go` — `cursor-agent --stream-json`
- `gemini.go` — `gemini --stream-json`
- `hermes.go` — ACP (Agent Client Protocol)
- `kimi.go` — ACP variant
- `kiro.go` — ACP variant
- `opencode.go` — `opencode run --json`
- `openclaw.go` — JSON mode
- `pi.go` — JSON mode

The interface is the same; each implementation is a few hundred lines
of "translate this CLI's protocol into our Messages." See
`upstream-readings/s04-registry.go.md` for the relevant excerpt.

## A taste of polymorphism

Notice the test:

```go
for _, b := range []agent.Backend{echoB, subB} {
    sess, _ := b.Execute(ctx, "hello", agent.ExecOptions{})
    // ...
}
```

The loop variable is `agent.Backend`. Inside the loop, code has *no
idea* which concrete struct it's dealing with. The s06 daemon will use
this same pattern — it holds a `map[runtimeID]agent.Backend` and
dispatches against whichever one is registered.
