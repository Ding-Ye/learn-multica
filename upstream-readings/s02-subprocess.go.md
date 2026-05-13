// upstream-readings/s02-subprocess.go.md
//
// Annotated excerpt from upstream multica's claude backend, focused on
// the subprocess-spawn-and-drain pattern.
//
// Source: multica-ai/multica@21b49eb / server/pkg/agent/claude.go
// License: modified Apache 2.0 (educational use)
//
// What to look for:
//   1) `runCtx, cancel := context.WithTimeout(...)` — every Backend
//      enforces a deadline. The CLI can hang for any reason; we never
//      trust it to terminate on its own.
//   2) `cmd.WaitDelay = 10 * time.Second` — after the context is
//      cancelled, exec.Cmd waits this long for the process to exit on
//      its own before SIGKILL'ing it. Without this, a slow shutdown
//      can deadlock the daemon.
//   3) `stderrBuf := newStderrTail(...)` — bounded ring buffer. The
//      reason it exists is in the comment quoted below.
//   4) The goroutine in s02 that scans stdout is the same loop as the
//      one in upstream, just simpler (we don't dispatch by JSON type
//      yet).

/*
func (b *claudeBackend) Execute(ctx context.Context, prompt string, opts ExecOptions) (*Session, error) {
    execPath := b.cfg.ExecutablePath
    if execPath == "" {
        execPath = "claude"
    }
    if _, err := exec.LookPath(execPath); err != nil {
        return nil, fmt.Errorf("claude executable not found at %q: %w", execPath, err)
    }

    timeout := opts.Timeout
    if timeout == 0 {
        timeout = 20 * time.Minute
    }
    runCtx, cancel := context.WithTimeout(ctx, timeout)

    args := buildClaudeArgs(opts, b.cfg.Logger)
    // ... (mcp-config temp file handling omitted) ...

    cmd := exec.CommandContext(runCtx, execPath, args...)
    hideAgentWindow(cmd)
    b.cfg.Logger.Info("agent command", "exec", execPath, "args", args)
    cmd.WaitDelay = 10 * time.Second
    if opts.Cwd != "" {
        cmd.Dir = opts.Cwd
    }
    cmd.Env = buildEnv(b.cfg.Env)

    stdout, err := cmd.StdoutPipe()
    if err != nil {
        cancel()
        return nil, fmt.Errorf("claude stdout pipe: %w", err)
    }
    stdin, err := cmd.StdinPipe()
    if err != nil {
        cancel()
        return nil, fmt.Errorf("claude stdin pipe: %w", err)
    }

    // Capture stderr into both the daemon log (as before) and a bounded tail
    // buffer so we can include the last few KB in Result.Error when claude
    // exits unexpectedly. Without the tail, an exit-code-only failure looks
    // like "claude exited with error: exit status 3" — which is useless for
    // root-causing V8 aborts, Bun panics, or any other CLI-side crash.
    stderrBuf := newStderrTail(newLogWriter(b.cfg.Logger, "[claude:stderr] "), agentStderrTailBytes)
    cmd.Stderr = stderrBuf

    if err := cmd.Start(); err != nil {
        closeStdin()
        cancel()
        return nil, fmt.Errorf("start claude: %w", err)
    }
    if err := writeClaudeInput(stdin, prompt); err != nil {
        closeStdin()
        cancel()
        _ = cmd.Wait()
        return nil, errors.New(withAgentStderr(fmt.Sprintf("write claude input: %v", err), "claude", stderrBuf.Tail()))
    }
    closeStdin()

    msgCh := make(chan Message, 256)
    resCh := make(chan Result, 1)

    go func() {
        defer cancel()
        defer close(msgCh)
        defer close(resCh)

        startTime := time.Now()
        var output strings.Builder
        var sessionID string
        finalStatus := "completed"
        var finalError string
        usage := make(map[string]TokenUsage)

        // Close stdout when the context is cancelled so scanner.Scan() unblocks.
        go func() {
            <-runCtx.Done()
            _ = stdout.Close()
        }()

        scanner := bufio.NewScanner(stdout)
        scanner.Buffer(make([]byte, 0, 1024*1024), 10*1024*1024)

        for scanner.Scan() {
            line := strings.TrimSpace(scanner.Text())
            if line == "" {
                continue
            }
            var msg claudeSDKMessage
            if err := json.Unmarshal([]byte(line), &msg); err != nil {
                continue
            }
            // ... (dispatch by msg.Type — covered in s03) ...
        }

        exitErr := cmd.Wait()
        duration := time.Since(startTime)

        if runCtx.Err() == context.DeadlineExceeded {
            finalStatus = "timeout"
        } else if runCtx.Err() == context.Canceled {
            finalStatus = "aborted"
        } else if exitErr != nil && finalStatus == "completed" {
            finalStatus = "failed"
            finalError = withAgentStderr(exitErr.Error(), "claude", stderrBuf.Tail())
        }

        resCh <- Result{ Status: finalStatus, Output: output.String(), DurationMs: duration.Milliseconds(), SessionID: sessionID, Usage: usage }
    }()

    return &Session{Messages: msgCh, Result: resCh}, nil
}
*/

// Reading notes:
//
// 1. The `if _, err := exec.LookPath(execPath); err != nil` upfront
//    check is a UX nicety — without it, the first "claude not found"
//    error comes back as a confusing "broken pipe" from the stdin
//    writer. Our s02 doesn't do this because `cat` is always present.
//
// 2. The `closeStdin()` ladder repeats because Go has no `defer` that
//    runs only on the failure path. Upstream uses a helper closure to
//    make this readable.
//
// 3. The "Close stdout when the context is cancelled" sub-goroutine is
//    THE trick for clean shutdown. Without it, `scanner.Scan()` blocks
//    on a closed-by-the-OS pipe and the parent goroutine never reaches
//    `cmd.Wait()`. We use the same pattern.
//
// 4. `msgCh` is buffered at 256 in upstream vs 32 in ours. The right
//    value depends on consumer speed. Too small → producer blocks on a
//    slow consumer. Too large → memory wasted. 256 is reasonable for a
//    web client consuming events at ~10 Hz; 32 is fine for our tests.
