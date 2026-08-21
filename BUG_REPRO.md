# Bug 复现说明

## Bug 是什么
请把部门看板的层级遍历恢复完整。 周期结束日期代表业务日的结束时刻；到当天开始时不能提前归档。请修正日期解析、过期判断和调度更新的边界语义，并覆盖当天的回归场景。 修复后请运行相关定向测试确认问题消失，并说明关键改动。

## 如何触发
在含 Bug 的工作区运行下面登记的定向测试。并发题使用竞态检测并重复 20 次，以稳定覆盖跨 goroutine 的调度与生命周期交错；其他题按契约中的单次定向测试复现。

## 运行指令
```bash
go test ./internal/scheduler -run '^TestPeriodEndDateNotExpiredAtStartOfDay$' -count=1
```

## 错误信息
执行后会看到目标测试失败，说明题面描述的生产行为仍未被正确处理。

## 错误堆栈
```text
$ go test ./internal/scheduler -run '^TestPeriodEndDateNotExpiredAtStartOfDay$' -count=1
--- FAIL: TestPeriodEndDateNotExpiredAtStartOfDay (0.00s)
    period_boundary_test.go:12: period archived at beginning of its end date
FAIL
FAIL	company-okr-system/internal/scheduler	0.711s
FAIL
exit= 1
```
