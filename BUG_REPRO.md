# Bug 复现说明

## Bug 是什么
请解决当前周期切换中的失败状态问题。 某个组织的周报通知失败或上下文取消时，不能阻断其他组织的周报任务。请修正调度循环的取消与错误处理策略，使单租户故障隔离。 修复后请运行相关定向测试确认问题消失，并说明关键改动。

## 如何触发
在含 Bug 的工作区运行下面登记的定向测试。并发题使用竞态检测并重复 20 次，以稳定覆盖跨 goroutine 的调度与生命周期交错；其他题按契约中的单次定向测试复现。

## 运行指令
```bash
go test ./internal/scheduler -run '^TestWeeklySummariesContinueAfterTenantCancellation$' -count=1
```

## 错误信息
执行后会看到目标测试失败，说明题面描述的生产行为仍未被正确处理。

## 错误堆栈
```text
$ go test ./internal/scheduler -run '^TestWeeklySummariesContinueAfterTenantCancellation$' -count=1
--- FAIL: TestWeeklySummariesContinueAfterTenantCancellation (0.00s)
    scheduler_test.go:25: later tenant skipped after cancellation: 1
FAIL
FAIL	company-okr-system/internal/scheduler	0.707s
FAIL
exit= 1
```
