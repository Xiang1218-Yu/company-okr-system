# Bug 复现说明

## Bug 是什么
请直接修复下面的生产问题： 跨周期父目标不能被挂到当前周期的目标树中。请从父目标查询、服务校验到错误返回完整修正，避免无效关系进入数据库。 修复后请运行相关定向测试确认问题消失，并说明关键改动。

## 如何触发
在含 Bug 的工作区运行下面登记的定向测试。并发题使用竞态检测并重复 20 次，以稳定覆盖跨 goroutine 的调度与生命周期交错；其他题按契约中的单次定向测试复现。

## 运行指令
```bash
go test ./internal/service -run '^TestCrossPeriodParentRejected$' -count=1
```

## 错误信息
执行后会看到目标测试失败，说明题面描述的生产行为仍未被正确处理。

## 错误堆栈
```text
$ go test ./internal/service -run '^TestCrossPeriodParentRejected$' -count=1
--- FAIL: TestCrossPeriodParentRejected (0.08s)
    cross_period_parent_test.go:48: cross-period parent accepted
FAIL
FAIL	company-okr-system/internal/service	1.593s
FAIL
exit= 1
```
