package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"company-okr-system/internal/middleware"
	"company-okr-system/internal/service"
)

type KRHandler struct {
	svc *service.KeyResultService
}

func NewKRHandler(svc *service.KeyResultService) *KRHandler {
	return &KRHandler{svc: svc}
}

type krReq struct {
	ObjectiveID  string  `json:"objective_id"`
	Title        string  `json:"title"`
	InitialValue float64 `json:"initial_value"`
	CurrentValue float64 `json:"current_value"`
	TargetValue  float64 `json:"target_value"`
	Weight       int     `json:"weight"`
	Unit         string  `json:"unit"`
}

func (h *KRHandler) Create(c *gin.Context) {
	p, _ := middleware.CurrentUser(c)
	var req krReq
	if err := c.ShouldBindJSON(&req); err != nil {
		bad(c, err.Error())
		return
	}
	kr, err := h.svc.Create(c.Request.Context(), service.KRInput{
		ObjectiveID: req.ObjectiveID, Title: req.Title,
		InitialValue: req.InitialValue, CurrentValue: req.CurrentValue,
		TargetValue: req.TargetValue, Weight: req.Weight, Unit: req.Unit,
	}, p.UserID)
	if err != nil {
		fail(c, err)
		return
	}
	created(c, kr)
}

func (h *KRHandler) Update(c *gin.Context) {
	p, _ := middleware.CurrentUser(c)
	var req krReq
	if err := c.ShouldBindJSON(&req); err != nil {
		bad(c, err.Error())
		return
	}
	kr, err := h.svc.Update(c.Request.Context(), c.Param("id"), service.KRInput{
		Title: req.Title, InitialValue: req.InitialValue,
		TargetValue: req.TargetValue, Weight: req.Weight, Unit: req.Unit,
	}, p.UserID)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, kr)
}

type progressReq struct {
	Value float64 `json:"value"`
	Note  string  `json:"note"`
}

func (h *KRHandler) UpdateProgress(c *gin.Context) {
	p, _ := middleware.CurrentUser(c)
	var req progressReq
	if err := c.ShouldBindJSON(&req); err != nil {
		bad(c, err.Error())
		return
	}
	kr, err := h.svc.UpdateProgress(c.Request.Context(), c.Param("id"),
		service.ProgressUpdate{Value: req.Value, Note: req.Note}, p.UserID)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, kr)
}

// BatchUpdate 同时更新多个 KR 进度。body: {"updates": {"<kr_id>": {"value":..,"note":..}}}
func (h *KRHandler) BatchUpdate(c *gin.Context) {
	p, _ := middleware.CurrentUser(c)
	var body struct {
		Updates map[string]struct {
			Value float64 `json:"value"`
			Note  string  `json:"note"`
		} `json:"updates"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		bad(c, err.Error())
		return
	}
	updates := make(map[string]service.ProgressUpdate, len(body.Updates))
	for id, u := range body.Updates {
		updates[id] = service.ProgressUpdate{Value: u.Value, Note: u.Note}
	}
	if err := h.svc.BatchUpdate(c.Request.Context(), updates, p.UserID); err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"updated": len(updates)})
}

func (h *KRHandler) History(c *gin.Context) {
	id := c.Param("id")
	// 按周聚合：granularity=week
	if c.Query("granularity") == "week" {
		weeks := 12
		if n, err := strconv.Atoi(c.Query("weeks")); err == nil && n > 0 {
			weeks = n
		}
		points, err := h.svc.HistoryWeekly(c.Request.Context(), id, weeks)
		if err != nil {
			fail(c, err)
			return
		}
		ok(c, points)
		return
	}
	days := 30
	if d := c.Query("days"); d != "" {
		if n, err := strconv.Atoi(d); err == nil && n > 0 {
			days = n
		}
	}
	hist, err := h.svc.History(c.Request.Context(), id, days)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, hist)
}

func (h *KRHandler) ListByObjective(c *gin.Context) {
	krs, err := h.svc.ListByObjective(c.Request.Context(), c.Query("objective_id"))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, krs)
}

// Delete 删除 KR。
func (h *KRHandler) Delete(c *gin.Context) {
	p, _ := middleware.CurrentUser(c)
	if err := h.svc.Delete(c.Request.Context(), c.Param("id"), p.UserID); err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"id": c.Param("id")})
}
