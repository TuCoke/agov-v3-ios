# biz —— 业务层(和框架物理隔离)

**一句话**:发小红书/评论这类**业务逻辑**都住这里;框架(`agent/`、`server/`)一个字都不知道。

## 为什么污染不了框架
- `biz/go.mod` **只依赖 MCP 客户端**,不依赖 `autogov1/agent`/`autogov1/server`。
  → 在 biz 里 `import "autogov1/agent/..."` 会**编译失败**(墙是编译期的)。
- biz 是**独立进程**,只通过 `http://127.0.0.1:9091/mcp` 调框架的**通用能力**(tap/ui_tap/find_text/ocr/input_text/launch_app…)。
- 业务词("小红书/发布/评论")只作为**参数**或 **profiles/*.yaml 里的数据**,从不进框架代码。

## 目录
- `main.go` —— 发帖示例(骨架):连 MCP → 走流程。
- `profiles/*.yaml` —— 每个平台一份**流程数据**(加平台=加 yaml,不改代码)。
- (以后)`engine/` 通用解释器、`policy/` 评论策略、`campaign/` 批量调度。

## 跑
```
cd biz && go mod tidy && go build ./...   # 独立模块,单独编译
./biz                                     # 连 MCP 跑流程(需框架 server 在 :9091)
```

## 对应 AutoGo
AutoGo 用"用户 JS 脚本 / SDK 程序在引擎外"隔离业务;我们用"**独立 module + MCP + 编译期依赖挡板**"隔离 —— 比脚本更硬(脚本还能反射乱调,这里连 import 都不行)。
