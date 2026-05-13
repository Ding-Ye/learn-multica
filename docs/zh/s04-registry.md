# s04 — 多 Backend 注册表

## 问题

我们已经有两种方式满足 `Backend`：进程内 echo（s01）和子进程包装（s02），
再加上把子进程输出解析成类型化事件的 JSON 解析器（s03）。真正的 multica
有**十一**种：`claude`、`codex`、`copilot`、`cursor`、`gemini`、`hermes`、
`kimi`、`kiro`、`opencode`、`openclaw`、`pi`。multica 里每个调度 Execute() 的
调用方 —— 守护进程、autopilot、提及解析器、HTTP handler —— 都*不应该*关心
拿到的具体是哪种 Backend。

我们需要一个统一入口："给我 X 类型 Agent 对应的 Backend。"

## 方案

```go
b, err := agent.New("claude", agent.Config{ExecutablePath: "/usr/local/bin/claude"})
```

`New(agentType, cfg) (Backend, error)` 是工厂。它按类型字符串分发，返回
合适的具体 struct，外部只看到 `Backend` 接口。未知类型显式报错 —— 而不是
静默回退到默认值 —— 所以一个拼写错误不会把任务路由到错误的 Agent。

## 它是怎么跑起来的

```
                      +---------+
   caller -- New("X") | switch  |--> echoBackend     （进程内）
                      |  on X   |--> subprocBackend  （拉 CLI，按行）
                      +---------+--> claudeBackend   （拉 CLI + stream-JSON 解析）
                      |
                      v
              Backend 接口
                      |
                      v
              caller.Execute(ctx, prompt, opts)
```

工厂是**唯一**知道名字的地方。新增第十二种 Backend 只要：

1. 写新文件 `mybackend.go`，一个 struct 实现 `Execute`。
2. 加一行 `case "mybackend": return &mybackendBackend{cfg: cfg}, nil`。

完事。系统其它地方一行都不用动。

## 这一节加了什么

- 三种具体 Backend 在一章里共存。`echoBackend`、`subprocBackend`、`claudeBackend`。前两个是 s01/s02 的精简版；`claudeBackend` 把 s02 和 s03 融合到了一起。
- 新的 `Config` struct：`ExecutablePath` + `Env`。每种 Backend 用它需要的字段，忽略不需要的。
- 测试套件证明的是**契约**：不管哪种 Backend，最终都给出 `Result.Status == "completed"`。具体 output 不同；shape 一致。
- 现实里的 claude Backend 烟雾测试用一个**打印 stream-JSON 的 shell 脚本**当假 claude。同样的技巧也是 CI 里测试真 multica Backend 的方式。

## 动手跑

```bash
go run ./agents/s04-registry
# --- backend: echo ---
#   [status]
#   [text] echo: ping
#   => status=completed output="echo: ping"
#
# --- backend: subproc ---
#   [text] ping
#   => status=completed output="ping\n"

go test ./agents/s04-registry
```

第三个测试临时写一个 shell 脚本：

```sh
#!/bin/sh
cat <<'EOF'
{"type":"system","session_id":"sess-x"}
{"type":"assistant","message":{"content":[{"type":"text","text":"hi from fake claude"}]}}
{"type":"result","session_id":"sess-x","result":"hi from fake claude"}
EOF
```

…然后把这个脚本当作 `New("claude", Config{ExecutablePath: script})` 的 CLI 来跑。整条端到端路径（子进程 fork + stream-JSON 解析 + canonical result）都跑过一遍，但**不需要装真的 claude**。

## 上游源码导读

`server/pkg/agent/agent.go:99-130` 就是这个工厂。十一种 Backend 各占一个文件：

- `claude.go` —— `--output-format stream-json`
- `codex.go` —— `codex app-server`（完全不同的协议）
- `copilot.go` —— GitHub Copilot CLI
- `cursor.go` —— `cursor-agent --stream-json`
- `gemini.go` —— `gemini --stream-json`
- `hermes.go` —— ACP (Agent Client Protocol)
- `kimi.go` —— ACP 变体
- `kiro.go` —— ACP 变体
- `opencode.go` —— `opencode run --json`
- `openclaw.go` —— JSON 模式
- `pi.go` —— JSON 模式

接口完全一样；每个实现是几百行"把这个 CLI 的协议翻译成我们的 Messages"。
详见 `upstream-readings/s04-registry.go.md`。

## 多态的味道

注意这个测试：

```go
for _, b := range []agent.Backend{echoB, subB} {
    sess, _ := b.Execute(ctx, "hello", agent.ExecOptions{})
    // ...
}
```

循环变量是 `agent.Backend`。循环体内代码*不知道*自己面对的是哪种具体
struct。s06 的守护进程会用同一个模式 —— 它持有 `map[runtimeID]agent.Backend`，
然后按注册的具体 Backend 分发。
