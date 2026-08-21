# Bug 复现说明

## Bug 是什么
请修复目标层级校验缺失造成的关系错误。 评论中的 @成员解析如果目录查询失败，评论接口必须把该错误传递给调用方，不能静默降级成普通评论通知。请修正接口、服务和仓储之间的错误传播。 修复后请运行相关定向测试确认问题消失，并说明关键改动。

## 如何触发
在含 Bug 的工作区运行下面登记的定向测试。并发题使用竞态检测并重复 20 次，以稳定覆盖跨 goroutine 的调度与生命周期交错；其他题按契约中的单次定向测试复现。

## 运行指令
```bash
go test ./internal/service -run '^TestResolveMentionsPropagatesMemberLookupError$' -count=1
```

## 错误信息
执行后会看到目标测试失败，说明题面描述的生产行为仍未被正确处理。

## 错误堆栈
```text
$ go test ./internal/service -run '^TestResolveMentionsPropagatesMemberLookupError$' -count=1
--- FAIL: TestResolveMentionsPropagatesMemberLookupError (0.02s)
    mention_error_test.go:50: member lookup error was swallowed: <nil>
FAIL
FAIL	company-okr-system/internal/service	0.766s
FAIL
exit= 1
```
