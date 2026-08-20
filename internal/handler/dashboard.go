package handler

import (
	"github.com/gin-gonic/gin"

	"company-okr-system/internal/middleware"
	"company-okr-system/internal/service"
)

type DashboardHandler struct {
	svc *service.DashboardService
}

func NewDashboardHandler(svc *service.DashboardService) *DashboardHandler {
	return &DashboardHandler{svc: svc}
}

// Company 公司级看板。
func (h *DashboardHandler) Company(c *gin.Context) {
	periodID := c.Query("period_id")
	items, err := h.svc.CompanyDashboard(c.Request.Context(), periodID)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, items)
}

// Department 部门级看板。
func (h *DashboardHandler) Department(c *gin.Context) {
	periodID := c.Query("period_id")
	teamID := c.Param("id")
	items, err := h.svc.DepartmentDashboard(c.Request.Context(), periodID, teamID)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, items)
}

// Me 个人看板。
func (h *DashboardHandler) Me(c *gin.Context) {
	p, _ := middleware.CurrentUser(c)
	periodID := c.Query("period_id")
	items, err := h.svc.MyDashboard(c.Request.Context(), periodID, p.UserID)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, items)
}
