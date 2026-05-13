// Session 03 — Parsing stream-JSON into typed Messages.
//
// The real Claude Code CLI emits stream-JSON: each line is a complete
// JSON object with a "type" field that says what kind of event it is.
// In s02 we treated every line as opaque text. Here we parse the JSON
// and dispatch by type — so a tool-use event becomes Message{Type:
// MessageToolUse, Tool: "...", CallID: "..."} instead of a wall of JSON.
//
// We do NOT spawn a real claude here — we feed the parser a recorded
// transcript so the chapter runs the same on every machine.
//
// Run:
//
//	go run ./agents/s03-stream-parser
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/Ding-Ye/learn-multica/agent"
)

// streamJSONLine is the shape of every line in claude --stream-json
// output. We don't need every field; we accept what we can use and
// ignore the rest. (Forward-compat: new fields don't break parsing.)
type streamJSONLine struct {
	Type      string `json:"type"`
	SessionID string `json:"session_id,omitempty"`

	// "assistant" / "user" events carry a Message subobject.
	Message *struct {
		Content []struct {
			Type   string         `json:"type"` // "text" | "tool_use" | "tool_result" | "thinking"
			Text   string         `json:"text,omitempty"`
			Name   string         `json:"name,omitempty"`     // for tool_use: tool name
			ID     string         `json:"id,omitempty"`       // for tool_use: call id
			Input  map[string]any `json:"input,omitempty"`    // for tool_use
			Output string         `json:"output,omitempty"`   // for tool_result
			CallID string         `json:"tool_use_id,omitempty"` // for tool_result
		} `json:"content,omitempty"`
	} `json:"message,omitempty"`

	// "result" event carries the final outcome.
	IsError    bool   `json:"is_error,omitempty"`
	ResultText string `json:"result,omitempty"`
}

// ParseStream reads line-delimited JSON from r and sends typed Messages
// down out. It returns the captured session_id (from the first system
// event, or empty) plus the final accumulated text output.
//
// This is a synchronous function — the caller decides whether to call
// it in a goroutine. The real Backend in s02 wraps it that way; for
// teaching we keep the parser separate from the subprocess machinery.
func ParseStream(r io.Reader, out chan<- agent.Message) (sessionID string, output string, finalErr string) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	var sb strings.Builder
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var ev streamJSONLine
		if err := json.Unmarshal([]byte(line), &ev); err != nil {
			// Malformed line — skip rather than abort. Real CLIs sometimes
			// interleave debug output, and we'd rather lose one event than
			// drop the session.
			continue
		}

		switch ev.Type {
		case "system":
			if ev.SessionID != "" {
				sessionID = ev.SessionID
			}
			out <- agent.Message{Type: agent.MessageStatus, Status: "running", SessionID: sessionID}
		case "assistant":
			if ev.Message == nil {
				continue
			}
			for _, c := range ev.Message.Content {
				switch c.Type {
				case "text":
					sb.WriteString(c.Text)
					out <- agent.Message{Type: agent.MessageText, Content: c.Text}
				case "tool_use":
					out <- agent.Message{
						Type:   agent.MessageToolUse,
						Tool:   c.Name,
						CallID: c.ID,
					}
				case "thinking":
					out <- agent.Message{Type: agent.MessageThinking, Content: c.Text}
				}
			}
		case "user":
			if ev.Message == nil {
				continue
			}
			for _, c := range ev.Message.Content {
				if c.Type == "tool_result" {
					out <- agent.Message{
						Type:    agent.MessageToolResult,
						Tool:    c.Name,
						CallID:  c.CallID,
						Content: c.Output,
					}
				}
			}
		case "result":
			if ev.SessionID != "" {
				sessionID = ev.SessionID
			}
			if ev.IsError {
				finalErr = ev.ResultText
			}
			if ev.ResultText != "" {
				sb.Reset()
				sb.WriteString(ev.ResultText)
			}
		}
	}
	return sessionID, sb.String(), finalErr
}

// Sample transcript modeled on a real claude --stream-json session.
// Three events: system (carries session_id), assistant (text + tool_use),
// user (tool_result), then assistant (final text), then result.
const sampleTranscript = `
{"type":"system","session_id":"sess-abc123"}
{"type":"assistant","message":{"content":[{"type":"text","text":"Let me read that file. "},{"type":"tool_use","id":"call_001","name":"Read","input":{"path":"main.go"}}]}}
{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"call_001","output":"package main\nfunc main() {}\n"}]}}
{"type":"assistant","message":{"content":[{"type":"text","text":"This is a minimal Go program."}]}}
{"type":"result","session_id":"sess-abc123","result":"This is a minimal Go program.","is_error":false}
`

func main() {
	out := make(chan agent.Message, 16)
	go func() {
		defer close(out)
		sessionID, output, errMsg := ParseStream(strings.NewReader(sampleTranscript), out)
		fmt.Printf("\n=== session=%s output=%q error=%q\n", sessionID, output, errMsg)
	}()
	for m := range out {
		switch m.Type {
		case agent.MessageStatus:
			fmt.Printf("[status] session=%s\n", m.SessionID)
		case agent.MessageToolUse:
			fmt.Printf("[tool-use] %s (call=%s)\n", m.Tool, m.CallID)
		case agent.MessageToolResult:
			fmt.Printf("[tool-result] call=%s output=%q\n", m.CallID, m.Content)
		case agent.MessageThinking:
			fmt.Printf("[thinking] %s\n", m.Content)
		default:
			fmt.Printf("[%s] %s\n", m.Type, m.Content)
		}
	}
}
