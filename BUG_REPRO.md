# Bug 复现说明

## Bug 是什么
调度任务需要具备租户级故障隔离能力。 构造目标树时，多个兄弟节点不能因为切片复用而互相串子节点。请修复节点组装和响应链路，让每个子目标只归属于真实父目标。 修复后请运行相关定向测试确认问题消失，并说明关键改动。

## 如何触发
在含 Bug 的工作区运行下面登记的定向测试。并发题使用竞态检测并重复 20 次，以稳定覆盖跨 goroutine 的调度与生命周期交错；其他题按契约中的单次定向测试复现。

## 运行指令
```bash
go test ./internal/service -run '^TestObjectiveParentsDoNotShareChildrenBacking$' -count=1
```

## 错误信息
执行后会看到目标测试失败，说明题面描述的生产行为仍未被正确处理。

## 错误堆栈
```text
$ go test ./internal/service -run '^TestObjectiveParentsDoNotShareChildrenBacking$' -count=1
--- FAIL: TestObjectiveParentsDoNotShareChildrenBacking (0.00s)
    tree_slice_test.go:15: sibling branch contaminated: []*service.ObjectiveNode{(*service.ObjectiveNode)(0x6e6a636ba3c0), (*service.ObjectiveNode)(0x6e6a636ba410)}
FAIL
FAIL	company-okr-system/internal/service	0.761s
FAIL
exit= 1
```
