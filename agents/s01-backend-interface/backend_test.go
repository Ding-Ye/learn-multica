package main

import (
	"context"
	"testing"
	"time"

	"github.com/Ding-Ye/learn-multica/agent"
)

func TestEchoBackendStreamsMessagesThenResult(t *testing.T) {
	b := &EchoBackend{}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	sess, err := b.Execute(ctx, "ping", agent.ExecOptions{})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}

	var seen []agent.MessageType
	for msg := range sess.Messages {
		seen = append(seen, msg.Type)
	}
	r := <-sess.Result

	if r.Status != "completed" {
		t.Errorf("status = %q, want completed", r.Status)
	}
	if r.SessionID != "echo-session-001" {
		t.Errorf("sessionID = %q, want echo-session-001", r.SessionID)
	}
	if len(seen) != 3 {
		t.Fatalf("got %d messages, want 3 (status, text, text)", len(seen))
	}
	if seen[0] != agent.MessageStatus {
		t.Errorf("first message type = %v, want status (so caller can pin session_id early)", seen[0])
	}
}

func TestEchoBackendRespectsContextCancellation(t *testing.T) {
	b := &EchoBackend{}
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // cancel before we start so the goroutine bails immediately

	sess, err := b.Execute(ctx, "ping", agent.ExecOptions{})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}

	// Drain whatever it produced before noticing the cancellation. The
	// important thing is that Messages eventually closes and Result fires
	// (or doesn't deadlock).
	done := make(chan struct{})
	go func() {
		for range sess.Messages {
		}
		<-sess.Result // may be the zero Result if cancel fired before res was written
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("session did not close within 1s of cancel")
	}
}
