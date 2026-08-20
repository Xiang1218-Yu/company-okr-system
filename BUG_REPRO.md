# Bug 复现记录

## Bug 是什么

实时通知没有把连接和事件限制在所属组织内：匿名浏览器可以完成实时连接，已登录用户可能收到其他组织的 KR 更新；每周汇总进入通知器时也会丢失组织上下文。

## 如何触发

1. 在两个组织各建立一个在线实时订阅，并并发产生各自的 KR 更新。
2. 不携带登录会话直接连接 `/ws`，随后使用浏览器会话 Cookie 再连接一次。
3. 创建两个组织后执行周报汇总派发，检查通知器收到的组织标识。

## 运行指令

```bash
go test ./internal/realtime -race -run '^TestHubRoutesTenantEventsOnlyToMatchingClients$' -count=1
go test ./internal/app -race -run '^TestWebSocketRequiresSessionButAcceptsBrowserSessionCookie$' -count=1
go test ./internal/scheduler -race -run '^TestWeeklySummaryNotificationsRetainOrganizationContext$' -count=1
```

## 错误信息

基线中三个定向检查均失败：实时事件跨组织投递、匿名实时握手成功、周报通知没有保留组织上下文。

## 错误堆栈

以下为初始含 Bug 环境实际执行后的原始输出：

```text
===== realtime =====
--- FAIL: TestHubRoutesTenantEventsOnlyToMatchingClients (0.00s)
    tenant_event_isolation_test.go:44: organization org-a received another organization's event: {OrgID: Type:kr_update RefID:org-b-kr-1 Value:2 ActorID: MentionedID: Summary: Timestamp:2026-08-20 12:30:46.886629 +0800 CST}
FAIL
FAIL	company-okr-system/internal/realtime	0.569s
FAIL
realtime_exit=1
===== websocket =====
[GIN-debug] [WARNING] Running in "debug" mode. Switch to "release" mode in production.
 - using env:	export GIN_MODE=release
 - using code:	gin.SetMode(gin.ReleaseMode)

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
FAIL	company-okr-system/internal/app	0.458s
FAIL
websocket_exit=1
===== scheduler =====
--- FAIL: TestWeeklySummaryNotificationsRetainOrganizationContext (0.08s)
    weekly_summary_tenant_test.go:58: weekly summaries lost or mixed organization context: [ ]
FAIL
FAIL	company-okr-system/internal/scheduler	0.432s
FAIL
scheduler_exit=1
```
