# system - 系统功能
---
提供与进程相关的查询与脚本进程重启。

## GetPid
<hr style="margin: 0;">

获取进程 PID。

- `processName` {string} 进程名；若为空字符串，返回**当前进程**的 PID。

```go
pid := system.GetPid("SpringBoard")
selfPid := system.GetPid("")
```

## GetMemoryUsage
<hr style="margin: 0;">

获取指定进程的内存使用量（KB）。

- `pid` {int} 进程 PID。

```go
kb := system.GetMemoryUsage(pid)
fmt.Println("Memory (KB):", kb)
```

## GetCpuUsage
<hr style="margin: 0;">

获取指定进程的 CPU 使用率。

- `pid` {int} 进程 PID。

```go
cpu := system.GetCpuUsage(pid)
fmt.Println("CPU (%):", cpu)
```

## RestartSelf
<hr style="margin: 0;">

重启当前脚本进程。

```go
system.RestartSelf()
```
