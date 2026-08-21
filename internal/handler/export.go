package handler

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"

	"company-okr-system/internal/service"
)

// ExportHandler 导出看板数据为真实 .xlsx（流式写 c.Writer）。
type ExportHandler struct {
	dash *service.DashboardService
}

func NewExportHandler(dash *service.DashboardService) *ExportHandler {
	return &ExportHandler{dash: dash}
}

// ObjectivesExcel 流式导出某周期公司目标为 xlsx。
// GET /export/objectives?period_id=
func (h *ExportHandler) ObjectivesExcel(c *gin.Context) {
	ctx := c.Request.Context()
	periodID := c.Query("period_id")
	if periodID == "" {
		bad(c, "period_id required")
		return
	}
	items, err := h.dash.CompanyDashboard(ctx, periodID)
	if err != nil {
		fail(c, err)
		return
	}

	f := excelize.NewFile()
	defer f.Close()
	sheet := "OKR"
	idx, _ := f.NewSheet(sheet)
	f.SetActiveSheet(idx)

	headers := []string{"目标标题", "负责人", "权重", "进度(%)", "状态", "KR数量"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		_ = f.SetCellValue(sheet, cell, h)
	}
	for r, it := range items {
		// 文件生成阶段贯通取消：客户端断开后尽快停止写行，不再继续填表与写流。
		if err := ctx.Err(); err != nil {
			fail(c, err)
			return
		}
		line := r + 2
		_ = f.SetCellValue(sheet, cellName(1, line), it.Title)
		_ = f.SetCellValue(sheet, cellName(2, line), it.OwnerName)
		_ = f.SetCellValue(sheet, cellName(3, line), it.Weight)
		_ = f.SetCellValue(sheet, cellName(4, line), it.Progress)
		_ = f.SetCellValue(sheet, cellName(5, line), it.Status)
		_ = f.SetCellValue(sheet, cellName(6, line), it.KRCount)
	}
	// 写流前最后确认未取消。
	if err := ctx.Err(); err != nil {
		fail(c, err)
		return
	}

	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="okr_objectives.xlsx"`))
	c.Status(http.StatusOK)
	if err := f.Write(c.Writer); err != nil {
		// 写流失败通常因客户端断开，仅返回；响应头已发送无法改状态码。
		_ = err
	}
}

func cellName(col, row int) string {
	n, _ := excelize.CoordinatesToCellName(col, row)
	return n
}
