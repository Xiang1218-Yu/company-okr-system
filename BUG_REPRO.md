# Bug 复现说明

## Bug 是什么
周报调度存在租户间相互影响。 调度多个组织的周报时，单个组织的取消或失败不应终止其余组织。请修正循环中的上下文和错误隔离。 修复后请运行对应的定向测试，说明修复范围和验证结果。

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
FAIL	company-okr-system/internal/scheduler	0.743s
FAIL
exit= 1
```
