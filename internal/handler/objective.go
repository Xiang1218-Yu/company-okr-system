package handler

import (
	"github.com/gin-gonic/gin"

	"company-okr-system/internal/middleware"
	"company-okr-system/internal/service"
)

type ObjectiveHandler struct {
	svc *service.ObjectiveService
}

func NewObjectiveHandler(svc *service.ObjectiveService) *ObjectiveHandler {
	return &ObjectiveHandler{svc: svc}
}

type objectiveReq struct {
	PeriodID     string            `json:"period_id"`
	ParentID     *string           `json:"parent_id"`
	OwnerID      string            `json:"owner_id"`
	TeamID       *string           `json:"team_id"`
	Title        string            `json:"title"`
	Description  string            `json:"description"`
	Weight       int               `json:"weight"`
	Status       string            `json:"status"`
	CustomFields map[string]string `json:"custom_fields,omitempty"`
}

func (h *ObjectiveHandler) Create(c *gin.Context) {
	p, _ := middleware.CurrentUser(c)
	var req objectiveReq
	if err := c.ShouldBindJSON(&req); err != nil {
		bad(c, err.Error())
		return
	}
	ownerID := req.OwnerID
	if ownerID == "" {
		ownerID = p.UserID
	}
	o, err := h.svc.Create(c.Request.Context(), service.ObjectiveInput{
		PeriodID: req.PeriodID, ParentID: req.ParentID, OwnerID: ownerID,
		TeamID: req.TeamID, Title: req.Title, Description: req.Description,
		Weight: req.Weight, Status: req.Status, CustomFields: req.CustomFields,
	}, p.UserID)
	if err != nil {
		fail(c, err)
		return
	}
	created(c, o)
}

func (h *ObjectiveHandler) Get(c *gin.Context) {
	o, err := h.svc.GetWithFields(c.Request.Context(), c.Param("id"))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, o)
}

// List 按周期列出目标，支持 ?owner_id=&team_id=&status= 筛选，附带自定义字段。
func (h *ObjectiveHandler) List(c *gin.Context) {
	periodID := c.Query("period_id")
	if periodID == "" {
		bad(c, "period_id required")
		return
	}
	objs, err := h.svc.ListWithFields(c.Request.Context(), periodID, service.ObjectiveFilter{
		OwnerID: c.Query("owner_id"),
		TeamID:  c.Query("team_id"),
		Status:  c.Query("status"),
	})
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, objs)
}

func (h *ObjectiveHandler) Update(c *gin.Context) {
	p, _ := middleware.CurrentUser(c)
	var req objectiveReq
	if err := c.ShouldBindJSON(&req); err != nil {
		bad(c, err.Error())
		return
	}
	o, err := h.svc.Update(c.Request.Context(), c.Param("id"), service.ObjectiveInput{
		PeriodID: req.PeriodID, ParentID: req.ParentID, OwnerID: req.OwnerID,
		TeamID: req.TeamID, Title: req.Title, Description: req.Description,
		Weight: req.Weight, Status: req.Status, CustomFields: req.CustomFields,
	}, p.UserID)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, o)
}

func (h *ObjectiveHandler) Delete(c *gin.Context) {
	p, _ := middleware.CurrentUser(c)
	if err := h.svc.Delete(c.Request.Context(), c.Param("id"), p.UserID); err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"id": c.Param("id")})
}

// Tree 返回目标对齐树。需 ?period_id=（前端默认传当前周期）。
func (h *ObjectiveHandler) Tree(c *gin.Context) {
	periodID := c.Query("period_id")
	if periodID == "" {
		bad(c, "period_id required")
		return
	}
	tree, err := h.svc.BuildTree(c.Request.Context(), periodID)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, tree)
}
