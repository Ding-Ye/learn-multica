# s03 — 解析 stream-JSON

## 问题

s02 里我们把子进程 stdout 的每一行当作不透明的文本处理。这对 `cat` 没问题，
因为 cat 只发文本。但真正的 claude CLI 不是 —— 它的 `--output-format
stream-json` 模式每行发一个 JSON 对象，每个对象都有 `type` 字段标识事件类型：

```jsonl
{"type":"system","session_id":"sess-abc123"}
{"type":"assistant","message":{"content":[{"type":"text","text":"Let me read that file. "},{"type":"tool_use","id":"call_001","name":"Read","input":{"path":"main.go"}}]}}
{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"call_001","output":"package main\n..."}]}}
{"type":"result","session_id":"sess-abc123","result":"...","is_error":false}
```

如果下游消费方想"工具运行时显示 spinner，工具结果回来时替换掉它"，我们
必须给它**类型化的事件**，不是原始 JSON 行。

## 方案

一个 `ParseStream` 函数：

- 按行扫。
- 试图 JSON 反序列化每一行；失败就**跳过**（不要中止 —— 真实 CLI 有时会
  在流中夹杂 debug 输出）。
- 按 `type` 分发：
  - `system` → 发一条 `MessageStatus` + 钉住 `session_id`。
  - `assistant` 的 content 项 → 按内部 `type` 分别发
    `MessageText` / `MessageToolUse` / `MessageThinking`。
  - `user` 的 `tool_result` 内容项 → `MessageToolResult`。
  - `result` → 携带最终输出和 error 标志。

## 它是怎么跑起来的

```
   stdout（行分隔 JSON）
        |
        v
   bufio.Scanner.Scan()
        |
        v
   json.Unmarshal 进 streamJSONLine
        |
        v
   switch ev.Type {
     "system"     → MessageStatus + 钉住 session_id
     "assistant"  → 遍历 content: MessageText | ToolUse | Thinking
     "user"       → 遍历 tool_result: MessageToolResult
     "result"     → 记录最终输出 + error 标志
   }
```

累加器 `sb` 从 `assistant` 事件里收文本作为兜底。如果后来 `result` 事件
带了 `result` 字段，那一字段是**权威的**，替换累加器 —— 这就是上游的行为。
没有这个 reset，assistant 的中途碎语会跟最终总结重复计算。

## 这一节加了什么

- 把**解析器和子进程拆开了**。s02 里同一个 goroutine 干了两件事。这里
  `ParseStream` 接收 `io.Reader` + `chan<- Message`，可以接任何源 —— 真实 stdout 或录制好的 transcript 都行。s04 章再把它接回 `SubprocessBackend`。
- 新输入类型 `streamJSONLine`：是个"胖"结构体，带可选子对象。已知字段照单全收，不认的字段静默忽略 —— 这是让 parser 在 claude 新增事件类型时仍然能跑的关键。
- 错乱的 JSON 行不再让会话中止。

## 动手跑

```bash
go run ./agents/s03-stream-parser
# [status] session=sess-abc123
# [text] Let me read that file.
# [tool-use] Read (call=call_001)
# [tool-result] call=call_001 output="package main\nfunc main() {}\n"
# [text] This is a minimal Go program.
#
# === session=sess-abc123 output="This is a minimal Go program." error=""

go test ./agents/s03-stream-parser
```

5 个测试，每个钉住一个行为：

1. **session_id 抓取** —— 来自 `system` 事件。
2. **tool_use 提取** —— 正确的 tool 名和 call_id。
3. **canonical result** —— `result` 事件的 `result` 字段胜出。
4. **垃圾容忍** —— 中间夹一行非 JSON 不会中止。
5. **error 传播** —— `is_error=true` 转为最终错误。

## 上游源码导读

parser 主体镜像 `server/pkg/agent/claude.go` 145–190 行。

| 我们的代码 | 上游 |
|---|---|
| `streamJSONLine` | `claudeSDKMessage` |
| `switch ev.Type { ... }` | 同样的 switch on `msg.Type` |
| `case "system": sessionID = ev.SessionID` | 一致 |
| `case "assistant"` 内容循环 | `b.handleAssistant(msg, msgCh, &output, usage)` |
| `case "user"` for tool_result | `b.handleUser(msg, msgCh)` |
| `case "result"` 重置 output | 一致 |

上游有、我们还没有的：

- **token 用量追踪** —— `assistant` 事件携带 usage；我们忽略。（加上很简单，为简洁省略。）
- **MessageLog** —— claude 会发 `log` 事件，带级别（warn/error）。我们不订阅。
- **`thinking` 细分** —— 上游对扩展思考内容有细粒度处理；我们把它压缩成单一 `MessageThinking`。

详见 `upstream-readings/s03-parser.go.md`。
