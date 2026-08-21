# Bug 复现说明

## Bug 是什么
请处理一条目标关系缺陷。 请修复目标层级校验：跨周期父目标不得进入当前周期的树和持久化关系。需要沿仓储查询、服务规则与错误返回核对完整链路。 修复后请运行对应的定向测试，说明修复范围和验证结果。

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
--- FAIL: TestCrossPeriodParentRejected (0.07s)
    cross_period_parent_test.go:48: cross-period parent accepted
FAIL
FAIL	company-okr-system/internal/service	0.798s
FAIL
exit= 1
```
