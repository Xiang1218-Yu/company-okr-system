# 0004 当前周期切换诊断复现

## Bug 是什么

管理员将当前 OKR 周期切换到无效链接所指向的周期时，切换接口错误地返回成功。仓储层先清空本组织的旧当前周期，再尝试启用目标周期；目标不存在或不属于该组织时没有实际更新，因此本组织最终没有当前周期。

## 如何触发

测试创建一个组织和一个已设为当前的有效周期，然后通过周期服务尝试把当前周期切换到不存在的周期 ID。随后读取当前周期，确认无效切换是否被拒绝、原有当前周期是否仍保留。

## 运行指令

```bash
go test ./internal/service -run '^TestSetCurrentRejectsMissingPeriodWithoutClearingCurrent$' -count=1
```

## 错误信息

含 Bug 的实现没有拒绝不存在的目标周期，测试会报告 `was accepted as current`，说明请求表面成功而实际目标周期并未生效。

## 错误堆栈

```text
--- FAIL: TestSetCurrentRejectsMissingPeriodWithoutClearingCurrent (0.01s)
    period_set_current_test.go:36: missing period 2d39cc38-018c-49f2-b784-6b475e57e9b1 was accepted as current
FAIL
FAIL	company-okr-system/internal/service	0.549s
FAIL
```
