package main

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/Ding-Ye/learn-multica/agent"
)

func TestNewReturnsConcreteBackendByType(t *testing.T) {
	cases := []struct {
		name    string
		wantErr bool
	}{
		{"echo", false},
		{"subproc", false},
		{"unknown", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b, err := New(tc.name, Config{ExecutablePath: "cat"})
			if (err != nil) != tc.wantErr {
				t.Fatalf("New(%q) err = %v, wantErr=%v", tc.name, err, tc.wantErr)
			}
			if !tc.wantErr && b == nil {
				t.Errorf("New(%q) returned nil backend with no error", tc.name)
			}
		})
	}
}

// All backends, when handed the same prompt, must produce a Result with
// status "completed". The OUTPUT differs by backend; the SHAPE does not.
func TestAllBackendsSatisfyTheSameContract(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip()
	}
	echoB, _ := New("echo", Config{})
	subB, _ := New("subproc", Config{ExecutablePath: "cat"})

	for _, b := range []agent.Backend{echoB, subB} {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		sess, err := b.Execute(ctx, "hello", agent.ExecOptions{})
		if err != nil {
			cancel()
			t.Fatalf("Execute: %v", err)
		}
		for range sess.Messages {
		}
		r := <-sess.Result
		if r.Status != "completed" {
			t.Errorf("backend status = %q, want completed", r.Status)
		}
		cancel()
	}
}

// Smoke test that the claude backend can drive a fake stream-JSON
// emitter end-to-end. We write a tiny shell script that prints a canned
// transcript and use it as the ExecutablePath.
func TestClaudeBackendDrivesStreamJSONEmitter(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses shell scripts")
	}
	dir := t.TempDir()
	script := filepath.Join(dir, "fake-claude.sh")
	body := `#!/bin/sh
cat <<'EOF'
{"type":"system","session_id":"sess-x"}
{"type":"assistant","message":{"content":[{"type":"text","text":"hi from fake claude"}]}}
{"type":"result","session_id":"sess-x","result":"hi from fake claude"}
EOF
`
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}

	b, err := New("claude", Config{ExecutablePath: script})
	if err != nil {
		t.Fatal(err)
	}
	sess, err := b.Execute(context.Background(), "", agent.ExecOptions{Timeout: 3 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	for range sess.Messages {
	}
	r := <-sess.Result
	if r.Status != "completed" {
		t.Errorf("status = %q (err=%q), want completed", r.Status, r.Error)
	}
	if r.SessionID != "sess-x" {
		t.Errorf("session_id = %q, want sess-x", r.SessionID)
	}
	if !strings.Contains(r.Output, "fake claude") {
		t.Errorf("output = %q, want canonical result text", r.Output)
	}
}
