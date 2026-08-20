# 0001 批量 KR 更新原子性复现

## Bug 是什么

批量提交多个关键结果（KR）的当前值时，关键结果和更新历史会先完成提交，随后目标聚合进度才被重新计算。若聚合写入失败，接口虽然返回失败，但已经写入的 KR 当前值和更新历史不会回滚，导致目标及其上级目标仍显示旧的聚合进度，留下可见的半成品状态。

## 如何触发

测试先创建一个包含父子目标和两个 KR 的组织数据，再为目标进度写入安装一个会拒绝更新的 SQLite 触发器。随后批量更新两个 KR。聚合步骤失败后，检查两个 KR 的当前值、更新历史以及父子目标进度是否仍保留原始状态。

## 运行指令

```bash
go test ./internal/service -run '^TestBatchUpdateRollsBackWhenAggregateFails$' -count=1
```

## 错误信息

命令会失败，并提示其中一个 KR 在请求失败后仍保留了部分更新：`kept a partial update`。触发器报告的底层数据库错误为 `forced aggregate failure`。

## 错误堆栈

```text
--- FAIL: TestBatchUpdateRollsBackWhenAggregateFails (0.02s)
    key_result_batch_atomicity_test.go:74: KR f1d13738-a09b-4eba-a6fc-1f79edae9fc1 kept a partial update: got 60 want 10 (err=constraint failed: forced aggregate failure (1811))
FAIL
FAIL	company-okr-system/internal/service	0.969s
FAIL
```
