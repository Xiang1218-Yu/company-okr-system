# Bug 复现说明

## Bug 是什么
实时推送链路存在租户隔离缺陷：事件在组织上下文中产生，但广播时没有只投递给同组织客户端；周报通知和 WebSocket 会话校验也必须保持同一边界。请修复跨层上下文传递、Hub 路由和调度通知，并用竞态检测验证。 修复后请运行相关定向测试，说明关键改动。

## 如何触发
在含 Bug 的工作区运行下面登记的定向测试。并发题使用竞态检测并重复 20 次，以稳定覆盖跨 goroutine 的调度与生命周期交错；其他题按契约中的单次定向测试复现。

## 运行指令
```bash
go test ./internal/realtime -run '^TestHubRoutesTenantEventsOnlyToMatchingClients$' -race -count=20
```
```bash
go test ./internal/app -run '^TestWebSocketRequiresSessionButAcceptsBrowserSessionCookie$' -race -count=20
```
```bash
go test ./internal/scheduler -run '^TestWeeklySummaryNotificationsRetainOrganizationContext$' -race -count=20
```

## 错误信息
执行后会看到目标测试失败，说明题面描述的生产行为仍未被正确处理。

## 错误堆栈
```text
[GIN-debug] GET    /static/*filepath         --> github.com/gin-gonic/gin.(*RouterGroup).createStaticHandler.func1 (4 handlers)
[GIN-debug] HEAD   /static/*filepath         --> github.com/gin-gonic/gin.(*RouterGroup).createStaticHandler.func1 (4 handlers)
[GIN-debug] GET    /                         --> company-okr-system/internal/app.NewRouter.func1 (4 handlers)
[GIN-debug] GET    /ws                       --> company-okr-system/internal/app.NewRouter.func2 (4 handlers)
[GIN-debug] POST   /api/v1/auth/register     --> company-okr-system/internal/handler.(*AuthHandler).Register-fm (4 handlers)
[GIN-debug] POST   /api/v1/auth/login        --> company-okr-system/internal/handler.(*AuthHandler).Login-fm (4 handlers)
[GIN-debug] GET    /api/v1/auth/me           --> company-okr-system/internal/handler.(*AuthHandler).Me-fm (5 handlers)
[GIN-debug] GET    /api/v1/periods           --> company-okr-system/internal/handler.(*PeriodHandler).List-fm (5 handlers)
[GIN-debug] GET    /api/v1/periods/current   --> company-okr-system/internal/handler.(*PeriodHandler).Current-fm (5 handlers)
[GIN-debug] GET    /api/v1/objectives        --> company-okr-system/internal/handler.(*ObjectiveHandler).List-fm (5 handlers)
[GIN-debug] GET    /api/v1/objectives/:id    --> company-okr-system/internal/handler.(*ObjectiveHandler).Get-fm (5 handlers)
[GIN-debug] POST   /api/v1/objectives        --> company-okr-system/internal/handler.(*ObjectiveHandler).Create-fm (5 handlers)
[GIN-debug] PUT    /api/v1/objectives/:id    --> company-okr-system/internal/handler.(*ObjectiveHandler).Update-fm (5 handlers)
[GIN-debug] DELETE /api/v1/objectives/:id    --> company-okr-system/internal/handler.(*ObjectiveHandler).Delete-fm (5 handlers)
[GIN-debug] GET    /api/v1/objectives/tree   --> company-okr-system/internal/handler.(*ObjectiveHandler).Tree-fm (5 handlers)
[GIN-debug] POST   /api/v1/key-results       --> company-okr-system/internal/handler.(*KRHandler).Create-fm (5 handlers)
[GIN-debug] PUT    /api/v1/key-results/:id   --> company-okr-system/internal/handler.(*KRHandler).Update-fm (5 handlers)
[GIN-debug] DELETE /api/v1/key-results/:id   --> company-okr-system/internal/handler.(*KRHandler).Delete-fm (5 handlers)
[GIN-debug] PUT    /api/v1/key-results/:id/progress --> company-okr-system/internal/handler.(*KRHandler).UpdateProgress-fm (5 handlers)
[GIN-debug] GET    /api/v1/key-results/:id/history --> company-okr-system/internal/handler.(*KRHandler).History-fm (5 handlers)
[GIN-debug] GET    /api/v1/key-results       --> company-okr-system/internal/handler.(*KRHandler).ListByObjective-fm (5 handlers)
[GIN-debug] POST   /api/v1/key-results/batch-update --> company-okr-system/internal/handler.(*KRHandler).BatchUpdate-fm (5 handlers)
[GIN-debug] GET    /api/v1/dashboard/company --> company-okr-system/internal/handler.(*DashboardHandler).Company-fm (5 handlers)
[GIN-debug] GET    /api/v1/dashboard/department/:id --> company-okr-system/internal/handler.(*DashboardHandler).Department-fm (5 handlers)
[GIN-debug] GET    /api/v1/dashboard/me      --> company-okr-system/internal/handler.(*DashboardHandler).Me-fm (5 handlers)
[GIN-debug] GET    /api/v1/teams             --> company-okr-system/internal/handler.(*OrgHandler).ListTeams-fm (5 handlers)
[GIN-debug] GET    /api/v1/teams/tree        --> company-okr-system/internal/handler.(*OrgHandler).TeamTree-fm (5 handlers)
[GIN-debug] GET    /api/v1/users             --> company-okr-system/internal/handler.(*OrgHandler).ListUsers-fm (5 handlers)
[GIN-debug] POST   /api/v1/comments          --> company-okr-system/internal/handler.(*CommentHandler).Create-fm (5 handlers)
[GIN-debug] GET    /api/v1/comments/:targetType/:targetId --> company-okr-system/internal/handler.(*CommentHandler).List-fm (5 handlers)
[GIN-debug] POST   /api/v1/feedbacks/like    --> company-okr-system/internal/handler.(*LikeHandler).Toggle-fm (5 handlers)
[GIN-debug] GET    /api/v1/feedbacks/like/count --> company-okr-system/internal/handler.(*LikeHandler).Count-fm (5 handlers)
[GIN-debug] POST   /api/v1/reviews/self      --> company-okr-system/internal/handler.(*ReviewHandler).SubmitSelf-fm (5 handlers)
[GIN-debug] GET    /api/v1/reviews           --> company-okr-system/internal/handler.(*ReviewHandler).GetByObjective-fm (5 handlers)
[GIN-debug] GET    /api/v1/reviews/period/:periodId --> company-okr-system/internal/handler.(*ReviewHandler).ListByPeriod-fm (5 handlers)
[GIN-debug] GET    /api/v1/reviews/:id/export --> company-okr-system/internal/handler.(*ReviewHandler).Export-fm (5 handlers)
[GIN-debug] GET    /api/v1/activities/recent --> company-okr-system/internal/handler.(*ActivityHandler).Recent-fm (5 handlers)
[GIN-debug] GET    /api/v1/export/objectives --> company-okr-system/internal/handler.(*ExportHandler).ObjectivesExcel-fm (5 handlers)
[GIN-debug] POST   /api/v1/periods           --> company-okr-system/internal/handler.(*PeriodHandler).Create-fm (6 handlers)
[GIN-debug] PUT    /api/v1/periods/:id       --> company-okr-system/internal/handler.(*PeriodHandler).Update-fm (6 handlers)
[GIN-debug] PUT    /api/v1/periods/:id/current --> company-okr-system/internal/handler.(*PeriodHandler).SetCurrent-fm (6 handlers)
[GIN-debug] PUT    /api/v1/periods/:id/archive --> company-okr-system/internal/handler.(*PeriodHandler).Archive-fm (6 handlers)
[GIN-debug] DELETE /api/v1/periods/:id       --> company-okr-system/internal/handler.(*PeriodHandler).Delete-fm (6 handlers)
[GIN-debug] POST   /api/v1/orgs              --> company-okr-system/internal/handler.(*OrgHandler).CreateOrg-fm (6 handlers)
[GIN-debug] GET    /api/v1/orgs              --> company-okr-system/internal/handler.(*OrgHandler).ListOrgs-fm (6 handlers)
[GIN-debug] POST   /api/v1/teams             --> company-okr-system/internal/handler.(*OrgHandler).CreateTeam-fm (6 handlers)
[GIN-debug] GET    /api/v1/audit-logs        --> company-okr-system/internal/handler.(*ActivityHandler).Audit-fm (6 handlers)
[GIN-debug] POST   /api/v1/reviews/manager   --> company-okr-system/internal/handler.(*ReviewHandler).SubmitManager-fm (6 handlers)
[GIN-debug] GET    /healthz                  --> company-okr-system/internal/app.NewRouter.func3 (4 handlers)
--- FAIL: TestWebSocketRequiresSessionButAcceptsBrowserSessionCookie (0.00s)
    websocket_auth_test.go:44: anonymous websocket handshake unexpectedly succeeded
FAIL
FAIL	company-okr-system/internal/app	0.910s
FAIL
exit= 1
$ go test ./internal/scheduler -run '^TestWeeklySummaryNotificationsRetainOrganizationContext$' -race -count=20
--- FAIL: TestWeeklySummaryNotificationsRetainOrganizationContext (0.07s)
    weekly_summary_tenant_test.go:58: weekly summaries lost or mixed organization context: [ ]
--- FAIL: TestWeeklySummaryNotificationsRetainOrganizationContext (0.07s)
    weekly_summary_tenant_test.go:58: weekly summaries lost or mixed organization context: [ ]
--- FAIL: TestWeeklySummaryNotificationsRetainOrganizationContext (0.06s)
    weekly_summary_tenant_test.go:58: weekly summaries lost or mixed organization context: [ ]
--- FAIL: TestWeeklySummaryNotificationsRetainOrganizationContext (0.07s)
    weekly_summary_tenant_test.go:58: weekly summaries lost or mixed organization context: [ ]
--- FAIL: TestWeeklySummaryNotificationsRetainOrganizationContext (0.07s)
    weekly_summary_tenant_test.go:58: weekly summaries lost or mixed organization context: [ ]
--- FAIL: TestWeeklySummaryNotificationsRetainOrganizationContext (0.07s)
    weekly_summary_tenant_test.go:58: weekly summaries lost or mixed organization context: [ ]
--- FAIL: TestWeeklySummaryNotificationsRetainOrganizationContext (0.07s)
    weekly_summary_tenant_test.go:58: weekly summaries lost or mixed organization context: [ ]
--- FAIL: TestWeeklySummaryNotificationsRetainOrganizationContext (0.07s)
    weekly_summary_tenant_test.go:58: weekly summaries lost or mixed organization context: [ ]
--- FAIL: TestWeeklySummaryNotificationsRetainOrganizationContext (0.07s)
    weekly_summary_tenant_test.go:58: weekly summaries lost or mixed organization context: [ ]
--- FAIL: TestWeeklySummaryNotificationsRetainOrganizationContext (0.07s)
    weekly_summary_tenant_test.go:58: weekly summaries lost or mixed organization context: [ ]
--- FAIL: TestWeeklySummaryNotificationsRetainOrganizationContext (0.07s)
    weekly_summary_tenant_test.go:58: weekly summaries lost or mixed organization context: [ ]
--- FAIL: TestWeeklySummaryNotificationsRetainOrganizationContext (0.07s)
    weekly_summary_tenant_test.go:58: weekly summaries lost or mixed organization context: [ ]
--- FAIL: TestWeeklySummaryNotificationsRetainOrganizationContext (0.07s)
    weekly_summary_tenant_test.go:58: weekly summaries lost or mixed organization context: [ ]
--- FAIL: TestWeeklySummaryNotificationsRetainOrganizationContext (0.07s)
    weekly_summary_tenant_test.go:58: weekly summaries lost or mixed organization context: [ ]
--- FAIL: TestWeeklySummaryNotificationsRetainOrganizationContext (0.07s)
    weekly_summary_tenant_test.go:58: weekly summaries lost or mixed organization context: [ ]
--- FAIL: TestWeeklySummaryNotificationsRetainOrganizationContext (0.08s)
    weekly_summary_tenant_test.go:58: weekly summaries lost or mixed organization context: [ ]
--- FAIL: TestWeeklySummaryNotificationsRetainOrganizationContext (0.08s)
    weekly_summary_tenant_test.go:58: weekly summaries lost or mixed organization context: [ ]
--- FAIL: TestWeeklySummaryNotificationsRetainOrganizationContext (0.07s)
    weekly_summary_tenant_test.go:58: weekly summaries lost or mixed organization context: [ ]
--- FAIL: TestWeeklySummaryNotificationsRetainOrganizationContext (0.07s)
    weekly_summary_tenant_test.go:58: weekly summaries lost or mixed organization context: [ ]
--- FAIL: TestWeeklySummaryNotificationsRetainOrganizationContext (0.07s)
    weekly_summary_tenant_test.go:58: weekly summaries lost or mixed organization context: [ ]
FAIL
FAIL	company-okr-system/internal/scheduler	2.208s
FAIL
exit= 1
```
