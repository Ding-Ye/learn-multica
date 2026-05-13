// Session 01 — The minimal Backend.
//
// We have no real CLI here yet. We just demonstrate the contract every
// backend will satisfy: Execute() returns a Session with two channels.
// EchoBackend pretends to be an agent by emitting two text Messages and
// a Result. This is the same shape as the real Claude / Codex / Copilot
// backends in upstream multica — only the body is fake.
//
// Run:
//
//	go run ./agents/s01-backend-interface
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/Ding-Ye/learn-multica/agent"
)

// EchoBackend is a fake Backend that streams a fixed sequence of events.
// In s02 we replace it with a real subprocess. The point of s01 is that
// callers who consume Session.Messages / Session.Result don't need to
// know which is which.
type EchoBackend struct{}

func (b *EchoBackend) Execute(ctx context.Context, prompt string, opts agent.ExecOptions) (*agent.Session, error) {
	msgs := make(chan agent.Message, 4)
	res := make(chan agent.Result, 1)

	go func() {
		defer close(msgs)
		defer close(res)
		start := time.Now()

		// First a status message that pins the session id. Real backends
		// emit this early so we have something to --resume against even
		// if the rest of the stream crashes.
		select {
		case msgs <- agent.Message{Type: agent.MessageStatus, Status: "starting", SessionID: "echo-session-001"}:
		case <-ctx.Done():
			return
		}

		// Then the "response" — for an echo backend that's just the prompt.
		select {
		case msgs <- agent.Message{Type: agent.MessageText, Content: "echo: " + prompt}:
		case <-ctx.Done():
			return
		}

		select {
		case msgs <- agent.Message{Type: agent.MessageText, Content: "(end)"}:
		case <-ctx.Done():
			return
		}

		res <- agent.Result{
			Status:     "completed",
			Output:     "echo: " + prompt + "\n(end)",
			DurationMs: time.Since(start).Milliseconds(),
			SessionID:  "echo-session-001",
		}
	}()

	return &agent.Session{Messages: msgs, Result: res}, nil
}

// Run a session and print everything we hear back. This is the caller
// pattern used in every later chapter — drain Messages until it closes,
// then take the single Result.
func runSession(b agent.Backend, prompt string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	sess, err := b.Execute(ctx, prompt, agent.ExecOptions{})
	if err != nil {
		return fmt.Errorf("execute: %w", err)
	}

	for msg := range sess.Messages {
		fmt.Printf("[%s] %s\n", msg.Type, formatMessage(msg))
	}
	r := <-sess.Result
	fmt.Printf("=> status=%s duration=%dms session=%s\n", r.Status, r.DurationMs, r.SessionID)
	return nil
}

func formatMessage(m agent.Message) string {
	switch m.Type {
	case agent.MessageStatus:
		return fmt.Sprintf("status=%s session=%s", m.Status, m.SessionID)
	default:
		return m.Content
	}
}

func main() {
	if err := runSession(&EchoBackend{}, "hello multica"); err != nil {
		fmt.Println("error:", err)
	}
}
