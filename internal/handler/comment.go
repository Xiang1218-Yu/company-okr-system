package handler

import (
	"github.com/gin-gonic/gin"

	"company-okr-system/internal/middleware"
	"company-okr-system/internal/service"
)

type CommentHandler struct {
	svc *service.CommentService
}

func NewCommentHandler(svc *service.CommentService) *CommentHandler {
	return &CommentHandler{svc: svc}
}

type commentReq struct {
	TargetType string `json:"target_type"`
	TargetID   string `json:"target_id"`
	Content    string `json:"content"`
	ParentID    *string `json:"parent_id"`
}

func (h *CommentHandler) Create(c *gin.Context) {
	p, _ := middleware.CurrentUser(c)
	var req commentReq
	if err := c.ShouldBindJSON(&req); err != nil {
		bad(c, err.Error())
		return
	}
	cm, err := h.svc.Create(c.Request.Context(), service.CommentInput{
		TargetType: req.TargetType, TargetID: req.TargetID,
		Content: req.Content, ParentID: req.ParentID,
	}, p.UserID)
	if err != nil {
		fail(c, err)
		return
	}
	created(c, cm)
}

func (h *CommentHandler) List(c *gin.Context) {
	tt := c.Param("targetType")
	tid := c.Param("targetId")
	list, err := h.svc.List(c.Request.Context(), tt, tid)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, list)
}
