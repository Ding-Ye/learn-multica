# s03 — Parsing stream-JSON

## Problem

In s02 we treated every line of subprocess stdout as opaque text. That
worked because `cat` only emits text. The real claude CLI doesn't — its
`--output-format stream-json` mode emits one JSON object per line, each
with a `type` field telling us what kind of event it is:

```jsonl
{"type":"system","session_id":"sess-abc123"}
{"type":"assistant","message":{"content":[{"type":"text","text":"Let me read that file. "},{"type":"tool_use","id":"call_001","name":"Read","input":{"path":"main.go"}}]}}
{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"call_001","output":"package main\n..."}]}}
{"type":"result","session_id":"sess-abc123","result":"...","is_error":false}
```

If a downstream consumer wants to "show a spinner while a tool is
running and replace it when the result comes back", we need to give it
**typed events**, not raw JSON lines.

## Solution

A `ParseStream` function that:

- Scans line-by-line.
- Tries to JSON-unmarshal each line; if that fails, **skip it** (don't
  abort — real CLIs sometimes log debug noise mid-stream).
- Switches on `type`:
  - `system` → emit a `MessageStatus` + capture `session_id`.
  - `assistant` content items → `MessageText`, `MessageToolUse`, or
    `MessageThinking` depending on the inner content `type`.
  - `user` content items with `tool_result` → `MessageToolResult`.
  - `result` → carries the canonical final output and an error flag.

## How it works

```
   stdout (line-delimited JSON)
        |
        v
   bufio.Scanner.Scan()
        |
        v
   json.Unmarshal into streamJSONLine
        |
        v
   switch ev.Type {
     "system"     → MessageStatus + pin session_id
     "assistant"  → for each content item: MessageText | ToolUse | Thinking
     "user"       → for each tool_result: MessageToolResult
     "result"     → record final output + error flag
   }
```

The accumulator `sb` collects text from `assistant` events as a
fallback. If the eventual `result` event carries a `result` field, that
becomes canonical and replaces the accumulator — this is upstream's
exact behavior. Without that reset, the assistant's pre-result chatter
would be double-counted with the final summary.

## What changed

- We **separated the parser from the subprocess**. In s02 the same
  goroutine did both. Here ParseStream takes an `io.Reader` and a
  `chan<- Message`, so it can run against any source — a real stdout
  or a recorded transcript. The s04 chapter wires it back into
  `SubprocessBackend`.
- New input type: `streamJSONLine` is a "fat" struct with optional
  subobjects. We accept fields we know and silently ignore the rest —
  this is what makes the parser forward-compatible when claude adds
  new event types.
- Malformed JSON lines no longer abort the session.

## Try it

```bash
go run ./agents/s03-stream-parser
# [status] session=sess-abc123
# [text] Let me read that file.
# [tool-use] Read (call=call_001)
# [tool-result] call=call_001 output="package main\nfunc main() {}\n"
# [text] This is a minimal Go program.
#
# === session=sess-abc123 output="This is a minimal Go program." error=""

go test ./agents/s03-stream-parser
```

Five tests, each pinning a single behavior:

1. **session_id pin** — comes from the `system` event.
2. **tool_use extraction** — the right tool name and call_id.
3. **canonical result** — the `result` event's `result` field wins.
4. **garbage tolerance** — a non-JSON line in the middle doesn't abort.
5. **error propagation** — `is_error=true` surfaces as a final error.

## Upstream source reading

The parser body mirrors `server/pkg/agent/claude.go` lines 145–190.

| Our code | Upstream |
|---|---|
| `streamJSONLine` | `claudeSDKMessage` |
| `switch ev.Type { ... }` | Same switch on `msg.Type` |
| `case "system": sessionID = ev.SessionID` | Same |
| `case "assistant"` content loop | `b.handleAssistant(msg, msgCh, &output, usage)` |
| `case "user"` for tool_result | `b.handleUser(msg, msgCh)` |
| `case "result"` resets output | Same |

What upstream has that we don't:

- **Token usage tracking** — the `assistant` event carries usage; we
  ignore it. (Trivial to add; skipped for clarity.)
- **MessageLog** — claude can emit `log` events with a level
  (warn/error). We don't subscribe.
- **`thinking` separation** — upstream has fine-grained handling for
  extended-thinking content; we collapse it into a single
  `MessageThinking`.

See `upstream-readings/s03-parser.go.md`.
