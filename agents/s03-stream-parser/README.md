# s03 — Stream-JSON parser

In s02 every line of stdout became a `Message{Type: text}`. That's
wrong — the real claude CLI emits **structured events**, one JSON
object per line. This chapter parses those events and dispatches them
to typed Messages.

## Run

```bash
go run ./agents/s03-stream-parser
go test ./agents/s03-stream-parser
```

## Δ from s02

- `SubprocessBackend` is **not** here yet. We isolate the parser so you
  can read it without subprocess noise. s04 wires them together.
- New types: `streamJSONLine` (input), and we now emit
  `MessageToolUse`, `MessageToolResult`, `MessageThinking`,
  `MessageStatus` instead of just `MessageText`.
- New behavior: a malformed line is **skipped**, not fatal — real CLIs
  sometimes interleave debug output.
- New behavior: the `result` event's `result` field is **canonical** —
  it replaces accumulated text. Without this we'd double-count the
  final assistant text.
