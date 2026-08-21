# Bug 复现说明

## Bug 概述

本题用于诊断：周期结束日零点被错误判定为已过期并提前归档。

## 运行指令

在含缺陷的基础环境中，于项目根目录执行下面的定向测试命令。测试会构造最小运行场景并检查预期行为；当前环境应稳定失败。

```bash
go test ./internal/scheduler -run '^TestPeriodEndDateNotExpiredAtStartOfDay$' -count=1
```

## 错误堆栈

```text
--- FAIL: TestPeriodEndDateNotExpiredAtStartOfDay (0.00s)
    period_boundary_test.go:12: period archived at beginning of its end date
FAIL
FAIL	company-okr-system/internal/scheduler	0.528s
```

## 稳定性结果

该定向红测已通过独立临时副本连续执行 20 次，20/20 命中失败，复现分类为 deterministic。诊断任务只记录问题定位证据，不执行修复验证。
