package handler

import (
	"github.com/gin-gonic/gin"

	"company-okr-system/internal/middleware"
	"company-okr-system/internal/service"
)

type LikeHandler struct {
	svc *service.LikeService
}

func NewLikeHandler(svc *service.LikeService) *LikeHandler {
	return &LikeHandler{svc: svc}
}

type likeReq struct {
	TargetType string `json:"target_type"`
	TargetID   string `json:"target_id"`
}

func (h *LikeHandler) Toggle(c *gin.Context) {
	p, _ := middleware.CurrentUser(c)
	var req likeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		bad(c, err.Error())
		return
	}
	if req.TargetType == "" {
		req.TargetType = "kr"
	}
	res, err := h.svc.Toggle(c.Request.Context(), req.TargetType, req.TargetID, p.UserID)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, res)
}

func (h *LikeHandler) Count(c *gin.Context) {
	tt := c.Query("target_type")
	tid := c.Query("target_id")
	if tt == "" {
		tt = "kr"
	}
	n, err := h.svc.Count(c.Request.Context(), tt, tid)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"count": n})
}
