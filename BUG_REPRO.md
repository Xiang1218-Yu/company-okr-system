# Bug 复现记录：团队创建越租户写入

## Bug 是什么

带有甲公司租户 context 的管理员可以在新建团队请求中填写乙公司的 `org_id`，服务层和 SQLite 写入层都没有约束该组织 ID 必须归属于当前请求租户。结果是团队会被持久化到乙公司的组织树，污染不同公司的数据边界。

## 如何触发

使用甲公司管理员的请求 context 调用新建团队流程，但把团队所属组织参数替换为乙公司的组织 ID。初始代码继续创建团队而不是返回租户不匹配错误。

## 运行指令

以下是在 Bug 基线目录实际执行的定向复现命令：

```bash
go test ./internal/service -run '^TestCreateTeamRejectsForeignOrganization$' -count=1
```

## 错误信息

测试断言发现外部组织 ID 对应的团队已经被成功创建，说明当前租户 context 没有约束写入目标组织。

## 错误堆栈

以下代码块保留了该命令实际执行后的原始失败输出：

```text
--- FAIL: TestCreateTeamRejectsForeignOrganization (0.01s)
    org_tenant_boundary_test.go:36: foreign organization team was created: 2787cbb6-687a-4bf8-9b7a-9095d046384e
FAIL
FAIL	company-okr-system/internal/service	0.531s
FAIL
exit=1
```
