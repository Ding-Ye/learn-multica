# s02 — 拉起真实的 CLI

## 问题

s01 里 `EchoBackend` 是进程内的演员。这足以讲清楚 channel 的编排，但
multica 的核心点是：演员是个**外部程序** —— `claude`、`codex`、`copilot`
等等。所以问题变成：怎么把"拉起一个二进制 → 喂 prompt → 流式读它输出"
包装成同一个 `Backend` 接口？

天真地 `exec.Command(...).Output()` 行不通，三条理由：

1. CLI 会跑几分钟；我们要**流式**消费 stdout，不能阻塞等终止。
2. CLI 可能崩；我们要把 stderr **保留下来用于诊断** ——"claude exited:
   status 3"这种空错误根本没法定位问题。
3. CLI 可能卡死；要有**超时**和逃生通道。

## 方案

`SubprocessBackend`：

- 用 `exec.CommandContext(ctx, ...)`，进程跟 context 同生共死。
- 设置 `cmd.WaitDelay`，让缓慢关闭不会永远卡住 goroutine。
- 把 stdout pipe 到 goroutine，按行扫描，每一行作为 `Message{Type: text}` 发出。
- 把 stderr pipe 到一个**有界 `stderrTail`** —— 只保留尾部 N 字节；进程非零退出时，把 tail 塞进 `Result.Error`。
- 把 prompt 写进 stdin 后立即关闭，让子进程看到 EOF 正常退出。

## 它是怎么跑起来的

```
   caller
     |
     v
   Execute(ctx, prompt, opts)
     |
     v
   exec.CommandContext(runCtx, program, args...)
     |---------- stdin <-- prompt（然后 EOF）
     |---------- stdout --> bufio.Scanner --> Messages chan
     |---------- stderr --> stderrTail（有界）
     v
   cmd.Wait() --> Result{ Status, Output, Error: stderrTail.Tail() }
```

两个 goroutine（一个喂 stdin、一个读 stdout）都受同一个 `runCtx` 约束。
不管调用方主动 cancel 还是超时触发，`stdout.Close()` 都会让
`scanner.Scan()` 解除阻塞，干净退出。

## 这一节加了什么

- `EchoBackend` 去掉了，**`SubprocessBackend`** 顶上。
- 新的辅助类型：**`stderrTail`** —— 环形缓冲只保留最后 N 字节。如果不限界，一个唠叨的 CLI 在失败前能漏掉好几 GB 内存。
- 我们现在持有 OS 资源（fd、进程）。每一条错误路径都必须 cancel + close。

## 动手跑

```bash
go run ./agents/s02-subprocess
# [text] line one
# [text] line two
# [text] line three
# => status=completed duration=4ms

go test ./agents/s02-subprocess
```

测试覆盖了三个否则只能从线上事故里学会的行为：

1. **正常路径** —— 3 行输入产生 3 条 Message。
2. **子进程失败** —— 退出码 3 + stderr 出现在 `Result.Error` 里。
3. **有界 tail** —— 写入超过容量时，从**头部**丢，不是从尾部。

## 上游源码导读

这一章的整体形状镜像了上游 `server/pkg/agent/claude.go` 60–200 行：

| 我们的代码 | 上游 |
|---|---|
| `exec.CommandContext` | `exec.CommandContext` |
| `cmd.WaitDelay = 2s` | `cmd.WaitDelay = 10s`（同思路，预算更宽） |
| `stderrTail` | `stderrTail`（`server/pkg/agent/stderr_tail.go`） |
| `scanner.Scan() → Messages` | `scanner.Scan() → handleAssistant/handleUser/...` |
| `cmd.Wait() → Result` | 同上，加上我们还没引入的 token 用量 + session_id |

上游有、我们还没有的：

- **JSON 类型化的消息** —— 上游把每行 stdout 解析成 `claudeSDKMessage`，类型字段标识 `assistant` / `user` / `system` / `result` / `log`。我们现在每行都按 text 抛出。**s03 修这个。**
- **session id 钉住** —— 上游第一条 `system` 事件就带 `session_id`。我们现在忽略它。**s04 修这个。**

详见 `upstream-readings/s02-subprocess.go.md` 的注解版。
