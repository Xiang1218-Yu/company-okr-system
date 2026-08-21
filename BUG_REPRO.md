# Bug 复现说明

## Bug 是什么
这是一个需要竞态验证的复盘提交问题。 团队树遇到历史孤儿节点时，仍应返回可用结果而不是让整个请求失败。请修复树构造和接口层的异常处理，保留孤儿节点的可见性。 修复后请运行相关定向测试确认问题消失，并说明关键改动。

## 如何触发
在含 Bug 的工作区运行下面登记的定向测试。并发题使用竞态检测并重复 20 次，以稳定覆盖跨 goroutine 的调度与生命周期交错；其他题按契约中的单次定向测试复现。

## 运行指令
```bash
go test ./internal/service -run '^TestBuildTeamTreeKeepsOrphanAsRoot$' -race -count=20
```

## 错误信息
执行后会看到目标测试失败，说明题面描述的生产行为仍未被正确处理。

## 错误堆栈
```text
$ go test ./internal/service -run '^TestBuildTeamTreeKeepsOrphanAsRoot$' -race -count=20
panic: runtime error: invalid memory address or nil pointer dereference
[signal SIGSEGV: segmentation violation code=0x2 addr=0x0 pc=0x104ccd380]

goroutine 56 [running]:
company-okr-system/internal/service.buildTeamTree(...)
	/Users/tog/Desktop/code/go标注/我的go/2026-08-21/company-okr-system__020/env/internal/service/org.go:135
company-okr-system/internal/service.TestBuildTeamTreeKeepsOrphanAsRoot.func2()
	/Users/tog/Desktop/code/go标注/我的go/2026-08-21/company-okr-system__020/env/internal/service/orphan_team_test.go:23 +0x3b0
created by company-okr-system/internal/service.TestBuildTeamTreeKeepsOrphanAsRoot in goroutine 52
	/Users/tog/Desktop/code/go标注/我的go/2026-08-21/company-okr-system__020/env/internal/service/orphan_team_test.go:21 +0x270
FAIL	company-okr-system/internal/service	0.875s
FAIL
exit= 1
```
