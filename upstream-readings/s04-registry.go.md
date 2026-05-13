// upstream-readings/s04-registry.go.md
//
// Annotated excerpt: the `agent.New` factory in upstream multica.
//
// Source: multica-ai/multica@21b49eb / server/pkg/agent/agent.go:97-130
// License: modified Apache 2.0 (educational use)
//
// What to look for:
//   1) The switch is exhaustive — every supported type has a case, and
//      the default branch returns a "supported: ..." error listing them.
//   2) Each backend struct is declared in its own file but constructed
//      uniformly here. The cfg is passed by value — backends are
//      cheap, no shared mutable state.
//   3) The `cfg.Logger = slog.Default()` fallback is the only "default
//      magic" in the factory; otherwise it's straight wiring.

/*
// New creates a Backend for the given agent type.
// Supported types: "claude", "codex", "copilot", "opencode", "openclaw",
// "hermes", "gemini", "pi", "cursor", "kimi", "kiro".
func New(agentType string, cfg Config) (Backend, error) {
    if cfg.Logger == nil {
        cfg.Logger = slog.Default()
    }

    switch agentType {
    case "claude":
        return &claudeBackend{cfg: cfg}, nil
    case "codex":
        return &codexBackend{cfg: cfg}, nil
    case "copilot":
        return &copilotBackend{cfg: cfg}, nil
    case "opencode":
        return &opencodeBackend{cfg: cfg}, nil
    case "openclaw":
        return &openclawBackend{cfg: cfg}, nil
    case "hermes":
        return &hermesBackend{cfg: cfg}, nil
    case "gemini":
        return &geminiBackend{cfg: cfg}, nil
    case "pi":
        return &piBackend{cfg: cfg}, nil
    case "cursor":
        return &cursorBackend{cfg: cfg}, nil
    case "kimi":
        return &kimiBackend{cfg: cfg}, nil
    case "kiro":
        return &kiroBackend{cfg: cfg}, nil
    default:
        return nil, fmt.Errorf("unknown agent type: %q (supported: claude, codex, copilot, opencode, openclaw, hermes, gemini, pi, cursor, kimi, kiro)", agentType)
    }
}

// launchHeaders maps each supported agent type to the user-visible skeleton
// that the daemon spawns before any custom_args are appended. This is
// intentionally minimal — only the command + subcommand (or a short mode
// label when there is no subcommand).
var launchHeaders = map[string]string{
    "claude":   "claude (stream-json)",
    "codex":    "codex app-server",
    "copilot":  "copilot (json)",
    "cursor":   "cursor-agent (stream-json)",
    "gemini":   "gemini (stream-json)",
    "hermes":   "hermes acp",
    "openclaw": "openclaw agent (json)",
    "opencode": "opencode run (json)",
    "pi":       "pi (json mode)",
    "kimi":     "kimi acp",
    "kiro":     "kiro-cli acp",
}
*/

// Reading notes:
//
// 1. `launchHeaders` is a sibling map that surfaces the *protocol shape*
//    each backend uses. The daemon prints it as a preview when users
//    extend `custom_args` so they understand what they're appending to.
//    This is an interesting bit of UX — a registry like ours could
//    have the same map and expose `LaunchHeader(type) string`.
//
// 2. Three protocol families across the eleven backends:
//    - stream-json: claude, cursor, gemini  (the format we parse in s03)
//    - ACP (Agent Client Protocol): hermes, kimi, kiro
//    - line-delimited JSON: codex, copilot, opencode, openclaw, pi
//    Each family has its own parsing branch in upstream. The Backend
//    interface hides all that from callers.
//
// 3. The fact that adding a new backend is *one new file + one case*
//    is what made it tractable for multica to grow from supporting 1
//    agent to 11 over a few months. Without the interface, every
//    caller (handler, daemon, autopilot, mention expander) would need
//    a switch — eleven copies of "what kind of agent is this?", which
//    drift over time.
//
// 4. The default branch errors instead of returning a no-op backend.
//    A typo in `agent_type` should fail loud, not silently work.
