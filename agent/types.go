// Package agent defines the unified Backend interface that every chapter
// shares. Each session under agents/sNN-*/ either re-uses these types
// directly or wraps them. Keeping a single types package across chapters
// is what lets the s_full integration chapter actually compile.
package agent

import (
	"context"
	"time"
)

// Backend abstracts over a "thing that can run a prompt and stream back
// events." In the upstream this hides 11 different CLI tools (claude,
// codex, copilot, cursor, gemini, hermes, kimi, kiro, opencode, openclaw,
// pi). In our chapters we add backends one at a time.
type Backend interface {
	Execute(ctx context.Context, prompt string, opts ExecOptions) (*Session, error)
}

// ExecOptions is what a caller passes to Execute. Most fields are optional;
// the only field that's universally honored is Cwd. Later chapters add
// behavior to additional fields (e.g. ResumeSessionID in s04).
type ExecOptions struct {
	Cwd             string
	Model           string
	SystemPrompt    string
	MaxTurns        int
	Timeout         time.Duration
	ResumeSessionID string
	CustomArgs      []string
}

// Session is the handle the caller uses to consume streaming output. Both
// channels are owned by the Backend. Messages is closed when the agent
// stops emitting events; Result receives exactly one value (then closes).
type Session struct {
	Messages <-chan Message
	Result   <-chan Result
}

// MessageType is the discriminator for streaming events.
type MessageType string

const (
	MessageText       MessageType = "text"
	MessageThinking   MessageType = "thinking"
	MessageToolUse    MessageType = "tool-use"
	MessageToolResult MessageType = "tool-result"
	MessageStatus     MessageType = "status"
	MessageError      MessageType = "error"
)

// Message is a single streaming event. Different MessageType values use
// different subsets of fields — empty fields are normal.
type Message struct {
	Type      MessageType
	Content   string
	Tool      string
	CallID    string
	Status    string
	SessionID string
}

// Result is the final outcome. Exactly one Result is delivered per Session.
type Result struct {
	Status     string // "completed" | "failed" | "timeout" | "cancelled"
	Output     string
	Error      string
	DurationMs int64
	SessionID  string
}
