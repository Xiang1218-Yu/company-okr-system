package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"company-okr-system/internal/service"
)

type ActivityHandler struct {
	svc *service.ActivityService
}

func NewActivityHandler(svc *service.ActivityService) *ActivityHandler {
	return &ActivityHandler{svc: svc}
}

func (h *ActivityHandler) Recent(c *gin.Context) {
	limit := 50
	if l := c.Query("limit"); l != "" {
		if n, err := strconv.Atoi(l); err == nil && n > 0 {
			limit = n
		}
	}
	acts, err := h.svc.Recent(c.Request.Context(), limit)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, acts)
}

// Audit 返回操作日志（仅管理员可访问，路由级 RequireRole 守护）。
func (h *ActivityHandler) Audit(c *gin.Context) {
	limit := 100
	if l := c.Query("limit"); l != "" {
		if n, err := strconv.Atoi(l); err == nil && n > 0 {
			limit = n
		}
	}
	logs, err := h.svc.ListAudit(c.Request.Context(), limit)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, logs)
}
