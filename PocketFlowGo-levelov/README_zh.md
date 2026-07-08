# PocketFlowGo

[English](README.md) | [中文](README_zh.md)

[PocketFlow](https://github.com/The-Pocket/PocketFlow) 的 Go 语言实现 — 仅需约 100 行代码的极简 LLM Agents 框架。

## 为什么选择 PocketFlowGo？

### 为什么用 Go 构建 LLM Agents？

尽管 Python 在 AI/ML 生态中占主导地位，但 Go 在生产环境部署 LLM Agent 时具有显著优势：

| 方面 | Python | Go |
|------|--------|-----|
| **部署** | 需要运行时、虚拟环境、依赖管理 | 单一静态二进制文件 |
| **性能** | 解释器开销、GIL 限制 | 原生编译、真正的并行 |
| **并发** | asyncio 复杂、线程受限 | Goroutines + Channels（简单强大） |
| **内存** | 占用较高 | 内存使用高效 |
| **类型安全** | 运行时错误 | 编译时保证 |
| **运维集成** | 需要额外工具 | 天然适配 K8s、Docker、云基础设施 |

### 适用场景

- 构建**生产级微服务**来编排 LLM 调用
- 在**容器化环境**（K8s、Docker）中部署 Agent
- 需要**高并发**处理数千个同时运行的 Agent 工作流
- 团队使用 **Go 技术栈**，希望保持一致性
- **边缘部署**场景，对二进制大小和启动时间有要求
- 构建利用 LLM 能力的**命令行工具**

### 设计理念

与原版 PocketFlow 一样，我们相信：

> *"最好的框架是你能完全理解的框架。"*

PocketFlowGo 保持同样的极简主义：
- **约 100 行核心代码** — 易于理解、修改和扩展
- **零外部依赖** — 仅使用 Go 标准库
- **无黑魔法** — 显式控制流，无隐藏行为

## 安装

```bash
go get github.com/lalolv/PocketFlowGo
```

## 快速开始

```go
package main

import (
    "fmt"
    pf "github.com/lalolv/PocketFlowGo"
)

func main() {
    // 创建节点
    node1 := pf.NewFuncNode(func(prepRes any) (any, error) {
        fmt.Println("节点 1 执行中")
        return "result1", nil
    })

    node2 := pf.NewFuncNode(func(prepRes any) (any, error) {
        fmt.Println("节点 2 执行中")
        return "result2", nil
    })

    // 链接节点（等同于 Python 的 node1 >> node2）
    node1.Then(node2)

    // 创建并运行流程
    flow := pf.NewFlow(node1)
    shared := pf.Shared{}
    flow.Run(shared)
}
```

## 语法对照：Python vs Go

| Python PocketFlow | Go PocketFlowGo |
|-------------------|-----------------|
| `node_a >> node_b` | `nodeA.Then(nodeB)` |
| `node_a - "action" >> node_b` | `nodeA.On("action").Then(nodeB)` |
| `async def exec_async()` | `func(ctx context.Context, prepRes any)` |
| `asyncio.gather()` | goroutines + `sync.WaitGroup` |

## 节点类型

| 类型 | 说明 |
|------|------|
| `BaseNode` | 基础节点，管理参数和后继节点 |
| `RetryNode` | 支持重试逻辑，可配置重试次数和等待时间 |
| `FuncNode` | 便捷的内联函数节点 |
| `BatchNode` | 顺序处理集合 |
| `AsyncNode` | 支持 context 的异步执行 |
| `AsyncBatchNode` | 异步批处理（顺序） |
| `AsyncParallelBatchNode` | 异步批处理（goroutine 并行） |

## 流程类型

| 类型 | 说明 |
|------|------|
| `Flow` | 基础节点编排 |
| `BatchFlow` | 处理多组参数 |
| `AsyncFlow` | 异步节点编排 |
| `AsyncBatchFlow` | 异步批处理（顺序） |
| `AsyncParallelBatchFlow` | 异步批处理（并行） |

## 示例

### 条件路由

```go
validator := pf.NewFuncNodeFull(
    func(shared pf.Shared) (any, error) {
        return shared["value"], nil
    },
    func(prepRes any) (any, error) {
        return prepRes.(int), nil
    },
    func(shared pf.Shared, prepRes, execRes any) (string, error) {
        if execRes.(int) > 100 {
            return "too_high", nil
        }
        return "valid", nil
    },
)

validator.On("valid").Then(successNode)
validator.On("too_high").Then(errorNode)
```

### 重试与降级

```go
node := pf.NewRetryNode(
    pf.WithMaxRetries(3),
    pf.WithWait(time.Second),
)
node.ExecFunc = func(prepRes any) (any, error) {
    return fetchData(prepRes)
}
node.ExecFallbackFunc = func(prepRes any, err error) (any, error) {
    return "降级数据", nil
}
```

### 并行处理

```go
node := pf.NewAsyncParallelBatchNode()
node.PrepFunc = func(ctx context.Context, shared pf.Shared) (any, error) {
    return []any{"url1", "url2", "url3"}, nil
}
node.ExecFunc = func(ctx context.Context, prepRes any) (any, error) {
    return fetch(ctx, prepRes.(string))
}

flow := pf.NewAsyncFlow(node)
flow.RunAsync(context.Background(), shared)
```

## 运行示例

```bash
go run ./examples/basic/       # 基础链式调用
go run ./examples/retry/       # 重试机制
go run ./examples/conditional/ # 条件路由
go run ./examples/parallel/    # 并行批处理
```

## 相关项目

- [PocketFlow](https://github.com/The-Pocket/PocketFlow) — Python 原版实现
- [PocketFlow Cookbook](https://github.com/The-Pocket/PocketFlow-Cookbook) — 示例模式和配方

## 许可证

MIT
