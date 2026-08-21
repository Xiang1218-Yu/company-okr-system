# Bug 复现说明

## Bug 是什么
脏数据下的团队树需要更稳健。 团队树包含历史孤儿节点时，接口仍应返回可用树。请修复父节点解析和响应错误处理，保留孤儿节点的可见信息。 修复后请运行对应的定向测试，说明修复范围和验证结果。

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
[signal SIGSEGV: segmentation violation code=0x2 addr=0x0 pc=0x100bc1380]

goroutine 13 [running]:
company-okr-system/internal/service.buildTeamTree(...)
	/Users/tog/Desktop/code/go标注/我的go/2026-08-21/company-okr-system__030/env/internal/service/org.go:135
company-okr-system/internal/service.TestBuildTeamTreeKeepsOrphanAsRoot.func2()
	/Users/tog/Desktop/code/go标注/我的go/2026-08-21/company-okr-system__030/env/internal/service/orphan_team_test.go:23 +0x3b0
created by company-okr-system/internal/service.TestBuildTeamTreeKeepsOrphanAsRoot in goroutine 9
	/Users/tog/Desktop/code/go标注/我的go/2026-08-21/company-okr-system__030/env/internal/service/orphan_team_test.go:21 +0x270
panic: runtime error: invalid memory address or nil pointer dereference
[signal SIGSEGV: segmentation violation code=0x2 addr=0x0 pc=0x100bc1380]

goroutine 11 [running]:
company-okr-system/internal/service.buildTeamTree(...)
	/Users/tog/Desktop/code/go标注/我的go/2026-08-21/company-okr-system__030/env/internal/service/org.go:135
company-okr-system/internal/service.TestBuildTeamTreeKeepsOrphanAsRoot.func2()
	/Users/tog/Desktop/code/go标注/我的go/2026-08-21/company-okr-system__030/env/internal/service/orphan_team_test.go:23 +0x3b0
created by company-okr-system/internal/service.TestBuildTeamTreeKeepsOrphanAsRoot in goroutine 9
	/Users/tog/Desktop/code/go标注/我的go/2026-08-21/company-okr-system__030/env/internal/service/orphan_team_test.go:21 +0x270
FAIL	company-okr-system/internal/service	0.830s
FAIL
exit= 1
```
