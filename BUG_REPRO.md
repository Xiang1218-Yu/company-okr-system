# Bug 复现说明

## Bug 是什么
请修正团队树在脏数据下的容错行为。 客户端取消 Excel 导出后，后续查询、补充数据和文件生成应尽快停止。请修复取消信号在 handler、service、repository 与导出层之间的传递，并保留正常导出行为。 修复后请运行相关定向测试确认问题消失，并说明关键改动。

## 如何触发
在含 Bug 的工作区运行下面登记的定向测试。并发题使用竞态检测并重复 20 次，以稳定覆盖跨 goroutine 的调度与生命周期交错；其他题按契约中的单次定向测试复现。

## 运行指令
```bash
go test ./internal/export -run '^TestExportObjectivesToExcelContextHonorsCancellation$' -count=1
```

## 错误信息
执行后会看到目标测试失败，说明题面描述的生产行为仍未被正确处理。

## 错误堆栈
```text
$ go test ./internal/export -run '^TestExportObjectivesToExcelContextHonorsCancellation$' -count=1
--- FAIL: TestExportObjectivesToExcelContextHonorsCancellation (0.00s)
    excel_context_test.go:12: export continued after request cancellation
FAIL
FAIL	company-okr-system/internal/export	0.789s
FAIL
exit= 1
```
