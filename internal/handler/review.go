package handler

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"company-okr-system/internal/config"
	"company-okr-system/internal/export"
	"company-okr-system/internal/middleware"
	"company-okr-system/internal/models"
	"company-okr-system/internal/repository"
	"company-okr-system/internal/service"
)

type ReviewHandler struct {
	svc  *service.ReviewService
	repo repository.Repository
	obj  *service.ObjectiveService
	cfg  *config.Config
	log  *zap.Logger
}

func NewReviewHandler(svc *service.ReviewService, obj *service.ObjectiveService, repo repository.Repository, cfg *config.Config, log *zap.Logger) *ReviewHandler {
	return &ReviewHandler{svc: svc, obj: obj, repo: repo, cfg: cfg, log: log}
}

type selfReviewReq struct {
	ObjectiveID string `json:"objective_id"`
	Score       int    `json:"score"`
	Comment     string `json:"comment"`
}

func (h *ReviewHandler) SubmitSelf(c *gin.Context) {
	p, _ := middleware.CurrentUser(c)
	var req selfReviewReq
	if err := c.ShouldBindJSON(&req); err != nil {
		bad(c, err.Error())
		return
	}
	r, err := h.svc.SubmitSelf(c.Request.Context(), service.SelfReviewInput{
		ObjectiveID: req.ObjectiveID, Score: req.Score, Comment: req.Comment,
	}, p.UserID)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, r)
}

type managerReviewReq struct {
	ObjectiveID string `json:"objective_id"`
	Score       int    `json:"score"`
	Comment     string `json:"comment"`
}

func (h *ReviewHandler) SubmitManager(c *gin.Context) {
	p, _ := middleware.CurrentUser(c)
	var req managerReviewReq
	if err := c.ShouldBindJSON(&req); err != nil {
		bad(c, err.Error())
		return
	}
	r, err := h.svc.SubmitManager(c.Request.Context(), service.ManagerReviewInput{
		ObjectiveID: req.ObjectiveID, Score: req.Score, Comment: req.Comment,
	}, p.UserID)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, r)
}

// ListByPeriod 周期复盘汇总。
func (h *ReviewHandler) ListByPeriod(c *gin.Context) {
	periodID := c.Param("periodId")
	list, err := h.svc.ListByPeriod(c.Request.Context(), periodID)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, list)
}

// GetByObjective 查询某目标的复盘评分。
func (h *ReviewHandler) GetByObjective(c *gin.Context) {
	objID := c.Query("objective_id")
	if objID == "" {
		bad(c, "objective_id required")
		return
	}
	r, err := h.svc.GetByObjective(c.Request.Context(), objID)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, r)
}

// Export 导出复盘报告为服务端生成的 PDF（纯 Go gopdf）。
// :id 为 objective_id。若尚未提交评分，渲染一份全“未评”的报告。
func (h *ReviewHandler) Export(c *gin.Context) {
	ctx := c.Request.Context()
	id := c.Param("id")
	r, err := h.svc.GetByObjective(ctx, id)
	if err != nil && !errors.Is(err, service.ErrNotFound) {
		fail(c, err)
		return
	}
	if r == nil {
		r = &models.Review{ObjectiveID: id}
	}
	// 补充数据阶段贯通取消：客户端断开后尽快停止后续查询与文件生成。
	if err := ctx.Err(); err != nil {
		fail(c, err)
		return
	}
	o, _ := h.obj.Get(ctx, id)
	ownerName := ""
	if o != nil {
		if u, err := h.repo.GetUserByID(ctx, o.OwnerID); err == nil {
			ownerName = u.Name
		}
	}
	krs, _ := h.repo.ListByObjective(ctx, id)
	periodName := ""
	if o != nil {
		if p, err := h.repo.GetPeriod(ctx, o.PeriodID); err == nil {
			periodName = p.Name
		}
	}
	// 文件生成前最后确认未取消，避免客户端已断开仍渲染 PDF。
	if err := ctx.Err(); err != nil {
		fail(c, err)
		return
	}
	data, err := export.RenderReviewReportPDF(export.ReviewReport{
		PeriodName:     periodName,
		ObjectiveTitle: objectiveTitle(o),
		OwnerName:      ownerName,
		SelfScore:      r.SelfScore,
		SelfComment:    r.SelfComment,
		ManagerScore:   r.ManagerScore,
		ManagerComment: r.ManagerComment,
		FinalScore:     r.FinalScore,
		Progress:       objectiveProgress(o),
		KRs:            krs,
		GeneratedAt:    time.Now(),
	}, h.cfg.PDF.FontPath, h.log)
	if err != nil {
		fail(c, err)
		return
	}
	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Disposition", `attachment; filename="review_`+id+`.pdf"`)
	c.Data(http.StatusOK, "application/pdf", data)
}

func objectiveTitle(o *models.Objective) string {
	if o == nil {
		return ""
	}
	return o.Title
}

func objectiveProgress(o *models.Objective) float64 {
	if o == nil {
		return 0
	}
	return o.Progress
}
