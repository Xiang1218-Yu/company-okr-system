# Bug 复现说明

## Bug 是什么
看板层级聚合出现遗漏。 部门看板必须覆盖所有后代团队的目标。请解决层级遍历只展开一层的问题，同时保持租户边界和现有筛选行为。 修复后请运行对应的定向测试，说明修复范围和验证结果。

## 如何触发
在含 Bug 的工作区运行下面登记的定向测试。并发题使用竞态检测并重复 20 次，以稳定覆盖跨 goroutine 的调度与生命周期交错；其他题按契约中的单次定向测试复现。

## 运行指令
```bash
go test ./internal/service -run '^TestDepartmentDashboardIncludesGrandchildObjectives$' -count=1
```

## 错误信息
执行后会看到目标测试失败，说明题面描述的生产行为仍未被正确处理。

## 错误堆栈
```text
$ go test ./internal/service -run '^TestDepartmentDashboardIncludesGrandchildObjectives$' -count=1
--- FAIL: TestDepartmentDashboardIncludesGrandchildObjectives (0.01s)
    grandchild_dashboard_test.go:41: grandchild objective omitted: 0
FAIL
FAIL	company-okr-system/internal/service	0.742s
FAIL
exit= 1
```
