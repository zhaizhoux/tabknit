# tabknit

**面向 LLM 上下文的 100% 无损表格化 JSON Token 压缩器 —— 消除工具返回 JSON 中的重复键名开销，立省 45%–67% 输入 Token 并内置自动往返无损校验。**

纯 Go 1.22+ 标准库零外部依赖，单二进制文件将 API/数据库/工具返回的 JSON 对象数组编码为表头只声明一次的紧凑表格格式（如 `issues[25]{id,priority,state,title}:`），并可随时 `tabknit unpack` 100% 无损还原原始 JSON 类型与结构。

## 核心特性

- **严格类型无损往返校验**：精确区分数字与数字字符串、布尔值与 `"true"`、`null` 与缺失稀疏键（`~`）、含逗号/换行字符串及内嵌 JSON 数组/对象，每次 `pack` 自动执行往返相等性断言。
- **一键压缩基准测评（`tabknit bench`）**：横向对比 Pretty JSON、Minified JSON 与 `tabknit` 紧凑格式的字节数、Token 节省比例与每万次调用美元节省额。
- **管道即用**：原生支持文件与 `stdin`/`stdout` 管道（`cat payload.json | tabknit pack -`）。

## 快速开始

```bash
go install github.com/zhaizhoux/tabknit/cmd/tabknit@latest

# 1) 100% 离线体验 25 条 Issue JSON 压缩与往返验证演示
tabknit demo

# 2) 无损压缩与还原 JSON
tabknit pack issues.json --out issues.tab
tabknit unpack issues.tab --pretty --out restored.json

# 3) 测评任意 JSON 文件的 Token 节省幅度
tabknit bench issues.json
```

## 开源协议

MIT License — 详见 [LICENSE](LICENSE)。
