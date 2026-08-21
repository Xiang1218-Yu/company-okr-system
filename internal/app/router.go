package app

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"company-okr-system/internal/handler"
	"company-okr-system/internal/middleware"
	"company-okr-system/internal/models"
	"company-okr-system/internal/realtime"
	"company-okr-system/internal/service"
)

// Router 依赖：所有 handler 与 hub。
type RouterDeps struct {
	Auth      *handler.AuthHandler
	Period    *handler.PeriodHandler
	Objective *handler.ObjectiveHandler
	KR        *handler.KRHandler
	Comment   *handler.CommentHandler
	Like      *handler.LikeHandler
	Dashboard *handler.DashboardHandler
	Review    *handler.ReviewHandler
	Activity  *handler.ActivityHandler
	Org       *handler.OrgHandler
	Export    *handler.ExportHandler
	Hub       *realtime.Hub
	JWT       service.JWTIssuer
}

// NewRouter 装配所有路由。单一职责：路由映射。
func NewRouter(d RouterDeps) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery(), middleware.CORS(), middleware.RequestLogger())

	// 静态前端
	r.Static("/static", "./web")
	r.GET("/", func(c *gin.Context) {
		c.File("./web/index.html")
	})
	// WebSocket：握手前必须校验会话（cookie 或 Bearer），匿名连接拒绝；
	// 通过后用解析出的 orgID 注册客户端，保证 Hub 按组织路由事件。
	r.GET("/ws", func(c *gin.Context) {
		p, ok := middleware.ResolveSession(c, d.JWT)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing or invalid session"})
			return
		}
		d.Hub.ServeWS(c.Writer, c.Request, p.OrgID)
	})

	api := r.Group("/api/v1")
	// 公开：注册/登录
	api.POST("/auth/register", d.Auth.Register)
	api.POST("/auth/login", d.Auth.Login)

	// 鉴权区：任意登录用户可访问（读 + 自评 + 自有目标写）
	auth := api.Group("")
	auth.Use(middleware.JWTAuth(d.JWT))
	{
		auth.GET("/auth/me", d.Auth.Me)

		auth.GET("/periods", d.Period.List)
		auth.GET("/periods/current", d.Period.Current)

		auth.GET("/objectives", d.Objective.List)
		auth.GET("/objectives/:id", d.Objective.Get)
		auth.POST("/objectives", d.Objective.Create)
		auth.PUT("/objectives/:id", d.Objective.Update)
		auth.DELETE("/objectives/:id", d.Objective.Delete)
		auth.GET("/objectives/tree", d.Objective.Tree)

		auth.POST("/key-results", d.KR.Create)
		auth.PUT("/key-results/:id", d.KR.Update)
		auth.DELETE("/key-results/:id", d.KR.Delete)
		auth.PUT("/key-results/:id/progress", d.KR.UpdateProgress)
		auth.GET("/key-results/:id/history", d.KR.History)
		auth.GET("/key-results", d.KR.ListByObjective)
		auth.POST("/key-results/batch-update", d.KR.BatchUpdate)

		auth.GET("/dashboard/company", d.Dashboard.Company)
		auth.GET("/dashboard/department/:id", d.Dashboard.Department)
		auth.GET("/dashboard/me", d.Dashboard.Me)

		auth.GET("/teams", d.Org.ListTeams)
		auth.GET("/teams/tree", d.Org.TeamTree)
		auth.GET("/users", d.Org.ListUsers)

		auth.POST("/comments", d.Comment.Create)
		auth.GET("/comments/:targetType/:targetId", d.Comment.List)

		auth.POST("/feedbacks/like", d.Like.Toggle)
		auth.GET("/feedbacks/like/count", d.Like.Count)

		auth.POST("/reviews/self", d.Review.SubmitSelf)
		auth.GET("/reviews", d.Review.GetByObjective)
		auth.GET("/reviews/period/:periodId", d.Review.ListByPeriod)
		auth.GET("/reviews/:id/export", d.Review.Export)

		auth.GET("/activities/recent", d.Activity.Recent)

		auth.GET("/export/objectives", d.Export.ObjectivesExcel)
	}

	// 管理员区：周期写/置顶/归档/删除、组织与团队管理、审计日志、上级评分
	adminOnly := api.Group("")
	adminOnly.Use(middleware.JWTAuth(d.JWT), middleware.RequireRole(models.RoleAdmin))
	{
		adminOnly.POST("/periods", d.Period.Create)
		adminOnly.PUT("/periods/:id", d.Period.Update)
		adminOnly.PUT("/periods/:id/current", d.Period.SetCurrent)
		adminOnly.PUT("/periods/:id/archive", d.Period.Archive)
		adminOnly.DELETE("/periods/:id", d.Period.Delete)

		adminOnly.POST("/orgs", d.Org.CreateOrg)
		adminOnly.GET("/orgs", d.Org.ListOrgs)
		adminOnly.POST("/teams", d.Org.CreateTeam)

		adminOnly.GET("/audit-logs", d.Activity.Audit)
	}

	// 团队/部门负责人区：上级评分
	mgrOnly := api.Group("")
	mgrOnly.Use(middleware.JWTAuth(d.JWT), middleware.RequireRole(models.RoleAdmin, models.RoleDeptLead, models.RoleTeamLead))
	{
		mgrOnly.POST("/reviews/manager", d.Review.SubmitManager)
	}

	// 健康检查
	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	return r
}
