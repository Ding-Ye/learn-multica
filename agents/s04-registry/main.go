// Session 04 — Multi-backend registry.
//
// Multica supports 11 different CLI coding agents. The switch over the
// agent-type string is the only place in the codebase that knows about
// the specific backends — every other caller talks to the Backend
// interface and doesn't care which one it got.
//
// We demonstrate the pattern with three backends:
//
//   - "echo"    — in-process (same as s01)
//   - "subproc" — fork a CLI (same plumbing as s02)
//   - "claude"  — fork a CLI + parse stream-JSON (s02 + s03)
//
// All three implement the same `agent.Backend` interface. Adding a
// twelfth would mean implementing the interface in a new file and
// adding one case to `New()`.
//
// Run:
//
//	go run ./agents/s04-registry
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"time"

	"github.com/Ding-Ye/learn-multica/agent"
)

// Config is what every backend needs at construction time.
type Config struct {
	ExecutablePath string
	Env            map[string]string
}

// New returns a Backend by name. Unknown types are an error — callers
// must opt in to specific backends rather than getting a silent fallback.
func New(agentType string, cfg Config) (agent.Backend, error) {
	switch agentType {
	case "echo":
		return &echoBackend{}, nil
	case "subproc":
		return &subprocBackend{cfg: cfg, program: cfg.ExecutablePath}, nil
	case "claude":
		return &claudeBackend{cfg: cfg}, nil
	default:
		return nil, fmt.Errorf("unknown agent type: %q (supported: echo, subproc, claude)", agentType)
	}
}

// ---- echo (s01 pattern) ----

type echoBackend struct{}

func (b *echoBackend) Execute(ctx context.Context, prompt string, opts agent.ExecOptions) (*agent.Session, error) {
	msgs := make(chan agent.Message, 2)
	res := make(chan agent.Result, 1)
	go func() {
		defer close(msgs)
		defer close(res)
		msgs <- agent.Message{Type: agent.MessageStatus, Status: "running", SessionID: "echo-001"}
		msgs <- agent.Message{Type: agent.MessageText, Content: "echo: " + prompt}
		res <- agent.Result{Status: "completed", Output: "echo: " + prompt, SessionID: "echo-001"}
	}()
	return &agent.Session{Messages: msgs, Result: res}, nil
}

// ---- subproc (s02 pattern, simplified) ----

type subprocBackend struct {
	cfg     Config
	program string
}

func (b *subprocBackend) Execute(ctx context.Context, prompt string, opts agent.ExecOptions) (*agent.Session, error) {
	prog := b.program
	if prog == "" {
		prog = "cat"
	}
	timeout := opts.Timeout
	if timeout == 0 {
		timeout = 5 * time.Second
	}
	runCtx, cancel := context.WithTimeout(ctx, timeout)

	cmd := exec.CommandContext(runCtx, prog)
	stdout, _ := cmd.StdoutPipe()
	stdin, _ := cmd.StdinPipe()
	if err := cmd.Start(); err != nil {
		cancel()
		return nil, err
	}
	go func() { _, _ = io.WriteString(stdin, prompt); _ = stdin.Close() }()

	msgs := make(chan agent.Message, 32)
	res := make(chan agent.Result, 1)
	go func() {
		defer cancel()
		defer close(msgs)
		defer close(res)
		start := time.Now()
		var out strings.Builder
		sc := bufio.NewScanner(stdout)
		for sc.Scan() {
			line := sc.Text()
			out.WriteString(line)
			out.WriteByte('\n')
			msgs <- agent.Message{Type: agent.MessageText, Content: line}
		}
		_ = cmd.Wait()
		res <- agent.Result{Status: "completed", Output: out.String(), DurationMs: time.Since(start).Milliseconds()}
	}()
	return &agent.Session{Messages: msgs, Result: res}, nil
}

// ---- claude (s03 pattern applied to subprocess) ----

type claudeBackend struct {
	cfg Config
}

func (b *claudeBackend) Execute(ctx context.Context, prompt string, opts agent.ExecOptions) (*agent.Session, error) {
	// For the demo we use a fake claude that simply prints a canned
	// stream-JSON transcript. Path is passed via ExecutablePath. The
	// real implementation would shell out to `claude --stream-json`.
	prog := b.cfg.ExecutablePath
	if prog == "" {
		return nil, fmt.Errorf("claude backend requires ExecutablePath (a stream-json emitter)")
	}
	timeout := opts.Timeout
	if timeout == 0 {
		timeout = 5 * time.Second
	}
	runCtx, cancel := context.WithTimeout(ctx, timeout)

	cmd := exec.CommandContext(runCtx, prog)
	stdout, _ := cmd.StdoutPipe()
	stdin, _ := cmd.StdinPipe()
	if err := cmd.Start(); err != nil {
		cancel()
		return nil, err
	}
	go func() { _, _ = io.WriteString(stdin, prompt); _ = stdin.Close() }()

	msgs := make(chan agent.Message, 32)
	res := make(chan agent.Result, 1)
	go func() {
		defer cancel()
		defer close(msgs)
		defer close(res)
		start := time.Now()
		var output strings.Builder
		var sessionID string
		finalStatus := "completed"
		var finalErr string

		sc := bufio.NewScanner(stdout)
		sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if line == "" {
				continue
			}
			var ev struct {
				Type       string `json:"type"`
				SessionID  string `json:"session_id"`
				IsError    bool   `json:"is_error"`
				ResultText string `json:"result"`
				Message    *struct {
					Content []struct {
						Type string `json:"type"`
						Text string `json:"text"`
						Name string `json:"name"`
						ID   string `json:"id"`
					} `json:"content"`
				} `json:"message"`
			}
			if err := json.Unmarshal([]byte(line), &ev); err != nil {
				continue
			}
			switch ev.Type {
			case "system":
				if ev.SessionID != "" {
					sessionID = ev.SessionID
				}
				msgs <- agent.Message{Type: agent.MessageStatus, Status: "running", SessionID: sessionID}
			case "assistant":
				if ev.Message == nil {
					continue
				}
				for _, c := range ev.Message.Content {
					switch c.Type {
					case "text":
						output.WriteString(c.Text)
						msgs <- agent.Message{Type: agent.MessageText, Content: c.Text}
					case "tool_use":
						msgs <- agent.Message{Type: agent.MessageToolUse, Tool: c.Name, CallID: c.ID}
					}
				}
			case "result":
				if ev.ResultText != "" {
					output.Reset()
					output.WriteString(ev.ResultText)
				}
				if ev.IsError {
					finalStatus = "failed"
					finalErr = ev.ResultText
				}
			}
		}
		_ = cmd.Wait()
		res <- agent.Result{
			Status:     finalStatus,
			Output:     output.String(),
			Error:      finalErr,
			DurationMs: time.Since(start).Milliseconds(),
			SessionID:  sessionID,
		}
	}()
	return &agent.Session{Messages: msgs, Result: res}, nil
}

// runWith prints all events from a Backend in the same shape regardless
// of which one was selected — the entire point of the interface.
func runWith(b agent.Backend, prompt string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	sess, err := b.Execute(ctx, prompt, agent.ExecOptions{})
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	for m := range sess.Messages {
		fmt.Printf("  [%s] %s\n", m.Type, m.Content)
	}
	r := <-sess.Result
	fmt.Printf("  => status=%s output=%q\n\n", r.Status, r.Output)
}

func main() {
	for _, name := range []string{"echo", "subproc"} {
		fmt.Printf("--- backend: %s ---\n", name)
		b, err := New(name, Config{ExecutablePath: "cat"})
		if err != nil {
			fmt.Println("New:", err)
			continue
		}
		runWith(b, "ping")
	}
}
