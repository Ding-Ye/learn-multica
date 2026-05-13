// upstream-readings/s01-agent-interface.go
//
// This file is an ANNOTATED EXCERPT of upstream multica's interface
// definition. It is not compiled (it's in a leading-underscore-equivalent
// directory by convention — we keep it under upstream-readings/ which is
// not a Go package). The aim is to let you read the real thing side-by-side
// with our chapter code.
//
// Source: multica-ai/multica@21b49eb / server/pkg/agent/agent.go
// License: modified Apache 2.0 (educational use)
//
// What to look for:
//   1) Backend has just ONE method. That's the whole abstraction.
//   2) Session.Messages is a receive-only channel — callers cannot send.
//   3) Session.Result also receive-only. The Backend owns the writer side.
//   4) Message is a "fat" struct with many optional fields; the Type field
//      selects which subset is populated.

/*

// Backend is the unified interface for executing prompts via coding agents.
type Backend interface {
    // Execute runs a prompt and returns a Session for streaming results.
    // The caller should read from Session.Messages (optional) and wait on
    // Session.Result for the final outcome.
    Execute(ctx context.Context, prompt string, opts ExecOptions) (*Session, error)
}

// ExecOptions configures a single execution.
type ExecOptions struct {
    Cwd                       string
    Model                     string
    SystemPrompt              string
    MaxTurns                  int
    Timeout                   time.Duration
    SemanticInactivityTimeout time.Duration
    ResumeSessionID           string          // if non-empty, resume a previous agent session
    ExtraArgs                 []string        // daemon-wide default CLI arguments
    CustomArgs                []string        // per-agent CLI arguments
    McpConfig                 json.RawMessage // if non-nil, MCP server config
}

// Session represents a running agent execution.
type Session struct {
    Messages <-chan Message
    Result   <-chan Result
}

// MessageType identifies the kind of Message.
type MessageType string

const (
    MessageText       MessageType = "text"
    MessageThinking   MessageType = "thinking"
    MessageToolUse    MessageType = "tool-use"
    MessageToolResult MessageType = "tool-result"
    MessageStatus     MessageType = "status"
    MessageError      MessageType = "error"
    MessageLog        MessageType = "log"
)

// Message is a unified event emitted by an agent during execution.
type Message struct {
    Type      MessageType
    Content   string         // text content (Text, Error, Log)
    Tool      string         // tool name (ToolUse, ToolResult)
    CallID    string         // tool call ID (ToolUse, ToolResult)
    Input     map[string]any // tool input (ToolUse)
    Output    string         // tool output (ToolResult)
    Status    string         // agent status string (Status)
    Level     string         // log level (Log)
    SessionID string         // backend session id (Status), for early resume-pointer pinning
}

// Result is the final outcome after an agent session completes.
type Result struct {
    Status     string // "completed", "failed", "aborted", "timeout", "cancelled"
    Output     string
    Error      string
    DurationMs int64
    SessionID  string
    Usage      map[string]TokenUsage
}

*/

// Reading notes:
//
// 1. The signatures alone don't say anything about whether the agent is
//    real or fake. That's intentional — the upstream EchoBackend
//    equivalent doesn't exist in their code, but if it did it would
//    implement the same Backend interface, which is exactly what our s01
//    EchoBackend does.
//
// 2. `Input map[string]any` and `Output string` on Message handle
//    arbitrarily-shaped tool calls (Read/Write/Bash/etc). We omit them
//    until s03 where we start parsing real tool-use events.
//
// 3. `Usage map[string]TokenUsage` keyed by *model name* — a single
//    session can hit multiple models (e.g. when an agent uses a smaller
//    model for sub-tasks). We don't track usage in our chapters.
//
// 4. The `ResumeSessionID` field is empty in chapter 1. s04 is where it
//    becomes load-bearing.
