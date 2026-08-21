# Bug 复现说明

## Bug 是什么
现在需要处理一个跨租户写入缺陷。 部门看板需要包含所有层级的下属目标，而不是只展开一层。请修复递归/遍历和查询链路，并保持不同租户的数据边界。 修复后请运行相关定向测试确认问题消失，并说明关键改动。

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
--- FAIL: TestDepartmentDashboardIncludesGrandchildObjectives (0.02s)
    grandchild_dashboard_test.go:41: grandchild objective omitted: 0
FAIL
FAIL	company-okr-system/internal/service	0.761s
FAIL
exit= 1
```
