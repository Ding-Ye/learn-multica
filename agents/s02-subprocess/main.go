// Session 02 — Forking a real CLI subprocess.
//
// s01's EchoBackend was an in-process actor. The real multica Backends
// fork a binary (claude, codex, ...) and read its stdout. This chapter
// builds that same plumbing without depending on a real coding-agent
// CLI: we use the `cat` binary as a stand-in for "a thing that emits
// lines on stdout."
//
// What you'll see in the upstream that we also have here:
//
//   - exec.CommandContext with a deadline so we don't hang forever.
//   - cmd.WaitDelay so a slow shutdown doesn't strand the daemon.
//   - Stdout piped, stderr captured to a *bounded* tail buffer so
//     unexpected stderr crashes can be surfaced in the final Result
//     without unbounded memory growth.
//   - A goroutine that drains stdout into the Message channel and a
//     final Result with the exit status.
//
// Run:
//
//	go run ./agents/s02-subprocess
package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/Ding-Ye/learn-multica/agent"
)

// stderrTail is a bounded writer. Anything written above maxBytes is
// dropped from the FRONT, keeping the tail. This mirrors
// upstream multica's stderrTail (server/pkg/agent/claude.go:92).
type stderrTail struct {
	mu       sync.Mutex
	max      int
	buf      []byte
	overflow bool
}

func newStderrTail(max int) *stderrTail { return &stderrTail{max: max} }

func (s *stderrTail) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.buf = append(s.buf, p...)
	if len(s.buf) > s.max {
		s.buf = s.buf[len(s.buf)-s.max:]
		s.overflow = true
	}
	return len(p), nil
}

func (s *stderrTail) Tail() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.overflow {
		return "...(truncated)...\n" + string(s.buf)
	}
	return string(s.buf)
}

// SubprocessBackend spawns `program` with `args`, feeds `prompt` to its
// stdin, and emits each line of stdout as a Message{Type: text}. A
// final Result carries the exit status and a tail of stderr.
type SubprocessBackend struct {
	Program string
	Args    []string
}

func (b *SubprocessBackend) Execute(ctx context.Context, prompt string, opts agent.ExecOptions) (*agent.Session, error) {
	timeout := opts.Timeout
	if timeout == 0 {
		timeout = 10 * time.Second
	}
	runCtx, cancel := context.WithTimeout(ctx, timeout)

	cmd := exec.CommandContext(runCtx, b.Program, b.Args...)
	cmd.WaitDelay = 2 * time.Second
	if opts.Cwd != "" {
		cmd.Dir = opts.Cwd
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		cancel()
		return nil, fmt.Errorf("stdout pipe: %w", err)
	}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		cancel()
		return nil, fmt.Errorf("stdin pipe: %w", err)
	}
	tail := newStderrTail(4 * 1024)
	cmd.Stderr = tail

	if err := cmd.Start(); err != nil {
		cancel()
		return nil, fmt.Errorf("start %s: %w", b.Program, err)
	}

	// Feed the prompt, then close stdin so the subprocess sees EOF.
	go func() {
		_, _ = io.WriteString(stdin, prompt)
		_ = stdin.Close()
	}()

	msgs := make(chan agent.Message, 32)
	res := make(chan agent.Result, 1)

	go func() {
		defer cancel()
		defer close(msgs)
		defer close(res)
		start := time.Now()

		scanner := bufio.NewScanner(stdout)
		scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
		var out strings.Builder

		for scanner.Scan() {
			line := scanner.Text()
			out.WriteString(line)
			out.WriteByte('\n')
			select {
			case msgs <- agent.Message{Type: agent.MessageText, Content: line}:
			case <-runCtx.Done():
				return
			}
		}

		exitErr := cmd.Wait()
		status := "completed"
		var errStr string
		if runCtx.Err() == context.DeadlineExceeded {
			status = "timeout"
			errStr = "timed out"
		} else if exitErr != nil {
			status = "failed"
			errStr = fmt.Sprintf("%s exited: %v\nstderr tail:\n%s", b.Program, exitErr, tail.Tail())
		}

		res <- agent.Result{
			Status:     status,
			Output:     out.String(),
			Error:      errStr,
			DurationMs: time.Since(start).Milliseconds(),
		}
	}()

	return &agent.Session{Messages: msgs, Result: res}, nil
}

func main() {
	// Demo: use `cat` so we don't need a real coding-agent CLI installed.
	// `cat` reads stdin (the prompt) and writes it back to stdout
	// line-by-line — the same shape as a CLI agent streaming output.
	b := &SubprocessBackend{Program: "cat"}
	sess, err := b.Execute(context.Background(), "line one\nline two\nline three\n", agent.ExecOptions{})
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	for m := range sess.Messages {
		fmt.Printf("[%s] %s\n", m.Type, m.Content)
	}
	r := <-sess.Result
	fmt.Printf("=> status=%s duration=%dms\n", r.Status, r.DurationMs)
	if r.Error != "" {
		fmt.Println("error tail:", r.Error)
	}
}
