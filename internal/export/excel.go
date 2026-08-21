package export

import (
	"context"
	"fmt"

	"github.com/xuri/excelize/v2"
)

// ObjectiveRow 导出目标看板的行数据。
type ObjectiveRow struct {
	Title      string
	Owner      string
	Department string
	Weight     int
	Progress   float64
	Status     string
	KRCount    int
}

// ExportObjectivesToExcel 导出目标列表为 Excel 文件路径。单一职责：Excel 写出。
func ExportObjectivesToExcel(periodName string, rows []ObjectiveRow) (string, error) {
	f := excelize.NewFile()
	defer f.Close()
	sheet := "OKR"
	idx, _ := f.NewSheet(sheet)
	f.SetActiveSheet(idx)

	headers := []string{"目标标题", "负责人", "部门", "权重", "进度(%)", "状态", "KR数量"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		_ = f.SetCellValue(sheet, cell, h)
	}
	_ = f.SetSheetRow(sheet, "A1", &headers)

	for r, row := range rows {
		line := r + 2
		_ = f.SetCellValue(sheet, cellName(1, line), row.Title)
		_ = f.SetCellValue(sheet, cellName(2, line), row.Owner)
		_ = f.SetCellValue(sheet, cellName(3, line), row.Department)
		_ = f.SetCellValue(sheet, cellName(4, line), row.Weight)
		_ = f.SetCellValue(sheet, cellName(5, line), row.Progress)
		_ = f.SetCellValue(sheet, cellName(6, line), row.Status)
		_ = f.SetCellValue(sheet, cellName(7, line), row.KRCount)
	}

	path := fmt.Sprintf("./data/export_%s.xlsx", sanitize(periodName))
	if err := f.SaveAs(path); err != nil {
		return "", err
	}
	return path, nil
}

func cellName(col, row int) string {
	n, _ := excelize.CoordinatesToCellName(col, row)
	return n
}

func sanitize(s string) string {
	out := make([]byte, 0, len(s))
	for _, c := range []byte(s) {
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') {
			out = append(out, c)
		}
	}
	return string(out)
}

// ExportObjectivesToExcelContext 贯通取消上下文：客户端取消后尽快停止行生成与写盘。
// 在生成首行前、每行之间分别检查 ctx，已取消时返回 ctx.Err() 而不再写文件。
func ExportObjectivesToExcelContext(ctx context.Context, periodName string, rows []ObjectiveRow) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	f := excelize.NewFile()
	defer f.Close()
	sheet := "OKR"
	idx, _ := f.NewSheet(sheet)
	f.SetActiveSheet(idx)
	for r, row := range rows {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		line := r + 1
		_ = f.SetCellValue(sheet, cellName(1, line), row.Title)
		_ = f.SetCellValue(sheet, cellName(2, line), row.Owner)
	}
	path := fmt.Sprintf("./data/export_%s.xlsx", sanitize(periodName))
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if err := f.SaveAs(path); err != nil {
		return "", err
	}
	return path, nil
}
