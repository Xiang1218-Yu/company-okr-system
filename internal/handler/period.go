package handler

import (
	"time"

	"github.com/gin-gonic/gin"

	"company-okr-system/internal/middleware"
	"company-okr-system/internal/service"
)

type PeriodHandler struct {
	svc *service.PeriodService
}

func NewPeriodHandler(svc *service.PeriodService) *PeriodHandler {
	return &PeriodHandler{svc: svc}
}

type periodReq struct {
	Name      string `json:"name"`
	StartDate string `json:"start_date"` // YYYY-MM-DD
	EndDate   string `json:"end_date"`
	Current   bool   `json:"current"`
	Status    string `json:"status"` // 可选，用于 Update
}

func (h *PeriodHandler) Create(c *gin.Context) {
	var req periodReq
	if err := c.ShouldBindJSON(&req); err != nil {
		bad(c, err.Error())
		return
	}
	start, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		bad(c, "invalid start_date")
		return
	}
	end, err := time.Parse("2006-01-02", req.EndDate)
	if err != nil {
		bad(c, "invalid end_date")
		return
	}
	p, err := h.svc.Create(c.Request.Context(), service.PeriodInput{
		Name: req.Name, StartDate: start, EndDate: end, Current: req.Current,
	})
	if err != nil {
		fail(c, err)
		return
	}
	created(c, p)
}

func (h *PeriodHandler) List(c *gin.Context) {
	ps, err := h.svc.List(c.Request.Context())
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, ps)
}

func (h *PeriodHandler) Current(c *gin.Context) {
	p, err := h.svc.GetCurrent(c.Request.Context())
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, p)
}

func (h *PeriodHandler) SetCurrent(c *gin.Context) {
	id := c.Param("id")
	if err := h.svc.SetCurrent(c.Request.Context(), id); err != nil {
		fail(c, err)
		return
	}
	_ = middleware.CurrentUser // 当前用户仅用于审计
	ok(c, gin.H{"id": id})
}

func (h *PeriodHandler) Archive(c *gin.Context) {
	id := c.Param("id")
	if err := h.svc.Archive(c.Request.Context(), id); err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"id": id})
}

func (h *PeriodHandler) Update(c *gin.Context) {
	p, _ := middleware.CurrentUser(c)
	var req periodReq
	if err := c.ShouldBindJSON(&req); err != nil {
		bad(c, err.Error())
		return
	}
	start, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		bad(c, "invalid start_date")
		return
	}
	end, err := time.Parse("2006-01-02", req.EndDate)
	if err != nil {
		bad(c, "invalid end_date")
		return
	}
	period, err := h.svc.Update(c.Request.Context(), c.Param("id"), service.PeriodInput{
		Name: req.Name, StartDate: start, EndDate: end, Status: req.Status,
	}, p.UserID)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, period)
}

func (h *PeriodHandler) Delete(c *gin.Context) {
	p, _ := middleware.CurrentUser(c)
	if err := h.svc.Delete(c.Request.Context(), c.Param("id"), p.UserID); err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"id": c.Param("id")})
}
