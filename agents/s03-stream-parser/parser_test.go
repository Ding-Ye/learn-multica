package main

import (
	"strings"
	"testing"

	"github.com/Ding-Ye/learn-multica/agent"
)

func collect(transcript string) (sessionID, output, errMsg string, msgs []agent.Message) {
	out := make(chan agent.Message, 32)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for m := range out {
			msgs = append(msgs, m)
		}
	}()
	sessionID, output, errMsg = ParseStream(strings.NewReader(transcript), out)
	close(out)
	<-done
	return
}

func TestParserPicksUpSessionIDFromSystemEvent(t *testing.T) {
	sid, _, _, _ := collect(sampleTranscript)
	if sid != "sess-abc123" {
		t.Errorf("session_id = %q, want sess-abc123", sid)
	}
}

func TestParserExtractsToolUseAndResult(t *testing.T) {
	_, _, _, msgs := collect(sampleTranscript)
	var toolUse, toolResult *agent.Message
	for i := range msgs {
		switch msgs[i].Type {
		case agent.MessageToolUse:
			toolUse = &msgs[i]
		case agent.MessageToolResult:
			toolResult = &msgs[i]
		}
	}
	if toolUse == nil {
		t.Fatalf("no tool-use message emitted")
	}
	if toolUse.Tool != "Read" || toolUse.CallID != "call_001" {
		t.Errorf("tool-use = %+v, want Tool=Read CallID=call_001", toolUse)
	}
	if toolResult == nil || toolResult.CallID != "call_001" {
		t.Errorf("tool-result missing or wrong CallID: %+v", toolResult)
	}
	if !strings.Contains(toolResult.Content, "package main") {
		t.Errorf("tool-result content lost: %q", toolResult.Content)
	}
}

func TestParserResetsOutputOnResultText(t *testing.T) {
	// The result event's "result" field is canonical — it replaces any
	// accumulated text output. This matches upstream behavior.
	_, output, _, _ := collect(sampleTranscript)
	if output != "This is a minimal Go program." {
		t.Errorf("output = %q, want canonical result text", output)
	}
}

func TestParserSkipsMalformedLines(t *testing.T) {
	tr := `{"type":"system","session_id":"sess-x"}
not json at all
{"type":"assistant","message":{"content":[{"type":"text","text":"ok"}]}}
{"type":"result","session_id":"sess-x","result":"ok"}`
	sid, output, _, msgs := collect(tr)
	if sid != "sess-x" {
		t.Errorf("session_id = %q, want sess-x — parser should not abort on garbage", sid)
	}
	if output != "ok" {
		t.Errorf("output = %q, want ok", output)
	}
	// Expect: 1 status + 1 text = 2 messages, since the garbage line is silently skipped.
	if len(msgs) != 2 {
		t.Errorf("got %d messages, want 2 (status + text); garbage line should be skipped", len(msgs))
	}
}

func TestParserReportsErrorResult(t *testing.T) {
	tr := `{"type":"system","session_id":"e1"}
{"type":"result","session_id":"e1","is_error":true,"result":"agent hit max turns"}`
	_, _, errMsg, _ := collect(tr)
	if errMsg != "agent hit max turns" {
		t.Errorf("errMsg = %q, want propagated error text", errMsg)
	}
}
