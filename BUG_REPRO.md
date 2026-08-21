# Bug 复现说明

## Bug 是什么
请针对动态查询的资源释放问题进行修复。 服务停止或 Hub 已退出时，断开连接的清理流程不能永久阻塞。请修复注销通道与生命周期协调，保证重复启停下 goroutine 和连接资源都能收敛。 修复后请运行相关定向测试确认问题消失，并说明关键改动。

## 如何触发
在含 Bug 的工作区运行下面登记的定向测试。并发题使用竞态检测并重复 20 次，以稳定覆盖跨 goroutine 的调度与生命周期交错；其他题按契约中的单次定向测试复现。

## 运行指令
```bash
go test ./internal/realtime -run '^TestUnregisterDoesNotBlockAfterHubStop$' -count=1
```

## 错误信息
执行后会看到目标测试失败，说明题面描述的生产行为仍未被正确处理。

## 错误堆栈
```text
$ go test ./internal/realtime -run '^TestUnregisterDoesNotBlockAfterHubStop$' -count=1
--- FAIL: TestUnregisterDoesNotBlockAfterHubStop (0.10s)
    hub_stop_test.go:18: unregister blocked after hub stopped
FAIL
FAIL	company-okr-system/internal/realtime	0.808s
FAIL
exit= 1
```
