# Bug 复现说明

## Bug 概述

本题用于诊断：目标树兄弟节点复用切片底层存储，导致分支互相污染。

## 运行指令

在含缺陷的基础环境中，于项目根目录执行下面的定向测试命令。测试会构造最小运行场景并检查预期行为；当前环境应稳定失败。

```bash
go test ./internal/service -run '^TestObjectiveParentsDoNotShareChildrenBacking$' -count=1
```

## 错误堆栈

```text
--- FAIL: TestObjectiveParentsDoNotShareChildrenBacking (0.00s)
    tree_slice_test.go:15: sibling branch contaminated: []*service.ObjectiveNode{(*service.ObjectiveNode)(0x454d39f00460), (*service.ObjectiveNode)(0x454d39f004b0)}
FAIL
FAIL	company-okr-system/internal/service	0.518s
```

## 稳定性结果

该定向红测已通过独立临时副本连续执行 20 次，20/20 命中失败，复现分类为 deterministic。诊断任务只记录问题定位证据，不执行修复验证。
