package main

import (
	"context"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/Ding-Ye/learn-multica/agent"
)

func TestSubprocessBackendEchoesLines(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses cat; skip on windows")
	}
	b := &SubprocessBackend{Program: "cat"}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	sess, err := b.Execute(ctx, "alpha\nbeta\ngamma\n", agent.ExecOptions{})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}

	var got []string
	for m := range sess.Messages {
		got = append(got, m.Content)
	}
	r := <-sess.Result
	if r.Status != "completed" {
		t.Fatalf("status = %q (err=%q), want completed", r.Status, r.Error)
	}
	if len(got) != 3 {
		t.Fatalf("got %d lines, want 3: %v", len(got), got)
	}
	for i, want := range []string{"alpha", "beta", "gamma"} {
		if got[i] != want {
			t.Errorf("line %d = %q, want %q", i, got[i], want)
		}
	}
}

func TestSubprocessBackendCapturesStderrTailOnFailure(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip()
	}
	// `false` writes nothing and exits non-zero.
	b := &SubprocessBackend{Program: "sh", Args: []string{"-c", "echo something on stderr 1>&2; exit 3"}}
	sess, err := b.Execute(context.Background(), "", agent.ExecOptions{Timeout: 3 * time.Second})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	for range sess.Messages {
	}
	r := <-sess.Result
	if r.Status != "failed" {
		t.Errorf("status = %q, want failed", r.Status)
	}
	if !strings.Contains(r.Error, "something on stderr") {
		t.Errorf("error %q missing stderr capture", r.Error)
	}
}

func TestStderrTailDropsHeadOnOverflow(t *testing.T) {
	tail := newStderrTail(10)
	tail.Write([]byte("0123456789ABCDE"))
	got := tail.Tail()
	if !strings.HasSuffix(got, "6789ABCDE") {
		t.Errorf("tail = %q, expected to end with 6789ABCDE", got)
	}
}
