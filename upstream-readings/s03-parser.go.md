// upstream-readings/s03-parser.go.md
//
// Annotated excerpt from upstream multica's claude stream-JSON parser.
//
// Source: multica-ai/multica@21b49eb / server/pkg/agent/claude.go:143-190
// License: modified Apache 2.0 (educational use)
//
// What to look for:
//   1) bufio.Scanner with a 10MB max line size — tool outputs can be
//      enormous (e.g. a Read of a big file). The default 64KB max
//      would silently truncate.
//   2) JSON unmarshal errors are NOT fatal — `continue` skips the line.
//   3) The switch over msg.Type is the heart of the parser. Each branch
//      either decorates the channel or pins per-session state.
//   4) `closeStdin()` inside the "result" branch is a quirk: once the
//      result event arrives, more input would be ignored anyway; closing
//      stdin signals the CLI to fully shut down.

/*
        scanner := bufio.NewScanner(stdout)
        scanner.Buffer(make([]byte, 0, 1024*1024), 10*1024*1024)

        for scanner.Scan() {
            line := strings.TrimSpace(scanner.Text())
            if line == "" {
                continue
            }

            var msg claudeSDKMessage
            if err := json.Unmarshal([]byte(line), &msg); err != nil {
                continue
            }

            switch msg.Type {
            case "assistant":
                b.handleAssistant(msg, msgCh, &output, usage)
            case "user":
                b.handleUser(msg, msgCh)
            case "system":
                if msg.SessionID != "" {
                    sessionID = msg.SessionID
                }
                trySend(msgCh, Message{Type: MessageStatus, Status: "running", SessionID: sessionID})
            case "result":
                closeStdin()
                sessionID = msg.SessionID
                if msg.ResultText != "" {
                    output.Reset()
                    output.WriteString(msg.ResultText)
                }
                if msg.IsError {
                    finalStatus = "failed"
                    finalError = msg.ResultText
                }
            case "log":
                if msg.Log != nil {
                    trySend(msgCh, Message{
                        Type:    MessageLog,
                        Level:   msg.Log.Level,
                        Content: msg.Log.Message,
                    })
                }
            }
        }
*/

// And the inner content handler:

/*
func (b *claudeBackend) handleAssistant(msg claudeSDKMessage, msgCh chan<- Message, output *strings.Builder, usage map[string]TokenUsage) {
    if msg.Message == nil {
        return
    }
    for _, c := range msg.Message.Content {
        switch c.Type {
        case "text":
            output.WriteString(c.Text)
            trySend(msgCh, Message{Type: MessageText, Content: c.Text})
        case "thinking":
            trySend(msgCh, Message{Type: MessageThinking, Content: c.Thinking})
        case "tool_use":
            trySend(msgCh, Message{
                Type:   MessageToolUse,
                Tool:   c.Name,
                CallID: c.ID,
                Input:  c.Input,
            })
        }
    }
    // Track usage from the message envelope (omitted for brevity).
}
*/

// Reading notes:
//
// 1. `trySend(msgCh, ...)` is the upstream's non-blocking send: if the
//    channel is full it drops the message rather than blocking the
//    parser. In our s03 we do a regular send because tests consume
//    quickly; in production you want trySend.
//
// 2. The result branch RESETS output before writing ResultText. Without
//    this, you'd append the canonical result on top of all the
//    incremental assistant text — the final string would be doubled.
//
// 3. `Input map[string]any` for tool_use lets the parser tolerate any
//    tool's input shape (Read takes "path", Bash takes "command", etc.)
//    without per-tool unmarshal logic.
//
// 4. The choice to use a fat-struct (`streamJSONLine` / `claudeSDKMessage`)
//    instead of `json.RawMessage` + nested unmarshal is intentional —
//    one allocation per line, simple Go code. The cost is that adding
//    a new top-level field elsewhere means editing the struct. Worth it.
