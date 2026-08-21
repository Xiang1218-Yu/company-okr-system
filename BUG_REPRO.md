# Bug 复现说明

## Bug 概述

本题用于诊断：部门看板遍历团队层级时遗漏孙团队目标。

## 运行指令

在含缺陷的基础环境中，于项目根目录执行下面的定向测试命令。测试会构造最小运行场景并检查预期行为；当前环境应稳定失败。

```bash
go test ./internal/service -run '^TestDepartmentDashboardIncludesGrandchildObjectives$' -count=1
```

## 错误堆栈

```text
--- FAIL: TestDepartmentDashboardIncludesGrandchildObjectives (0.01s)
    grandchild_dashboard_test.go:41: grandchild objective omitted: 0
FAIL
FAIL	company-okr-system/internal/service	0.514s
```

## 稳定性结果

该定向红测已通过独立临时副本连续执行 20 次，20/20 命中失败，复现分类为 deterministic。诊断任务只记录问题定位证据，不执行修复验证。
