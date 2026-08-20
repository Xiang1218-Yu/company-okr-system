package export

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"go.uber.org/zap"

	"github.com/signintech/gopdf"
	"golang.org/x/image/font/gofont/goregular"
)

// RenderReviewReportPDF 渲染复盘报告为 PDF 字节流。
// fontPath 配置的 CJK TrueType(.ttf) 路径，留空则按系统常见路径搜索，仍无则用内嵌 ASCII 字体。
func RenderReviewReportPDF(r ReviewReport, fontPath string, log *zap.Logger) ([]byte, error) {
	pdf := gopdf.GoPdf{}
	pdf.Start(gopdf.Config{PageSize: *gopdf.PageSizeA4})
	defer pdf.Close()

	family, cjk, err := registerFont(&pdf, fontPath, log)
	if err != nil {
		return nil, err
	}

	// 标题
	if err := pdf.SetFont(family, "", 18); err != nil {
		return nil, err
	}
	pdf.SetLeftMargin(40)
	pdf.SetTopMargin(40)
	pdf.AddPage()
	pdf.SetX(40)
	_ = pdf.CellWithOption(nil, "OKR 复盘报告", gopdf.CellOption{Align: gopdf.Left})

	pdf.SetY(pdf.GetY() + 10)
	if err := pdf.SetFont(family, "", 9); err != nil {
		return nil, err
	}
	pdf.SetX(40)
	_ = pdf.CellWithOption(nil, fmt.Sprintf("周期：%s ｜ 生成时间：%s", r.PeriodName, r.GeneratedAt.Format("2006-01-02 15:04")), gopdf.CellOption{Align: gopdf.Left})

	// 标签值表
	pdf.SetY(pdf.GetY() + 16)
	if err := pdf.SetFont(family, "", 11); err != nil {
		return nil, err
	}
	labelVal := [][2]string{
		{"目标", r.ObjectiveTitle},
		{"负责人", r.OwnerName},
		{"完成进度", fmt.Sprintf("%.1f%%", r.Progress)},
		{"自评得分", scoreStr(r.SelfScore)},
		{"上级评分", scoreStr(r.ManagerScore)},
		{"最终得分", finalStr(r.FinalScore)},
	}
	for _, kv := range labelVal {
		pdf.SetX(40)
		_ = pdf.CellWithOption(&gopdf.Rect{W: 100, H: 20}, kv[0], gopdf.CellOption{Align: gopdf.Left, Border: 0})
		_ = pdf.CellWithOption(&gopdf.Rect{W: 400, H: 20}, kv[1], gopdf.CellOption{Align: gopdf.Left, Border: 0})
		pdf.SetY(pdf.GetY() + 20)
	}

	// 自评说明 / 上级评语
	sections := [][2]string{
		{"自评说明", r.SelfComment},
		{"上级评语", r.ManagerComment},
	}
	for _, sec := range sections {
		pdf.SetY(pdf.GetY() + 6)
		if err := pdf.SetFont(family, "", 13); err != nil {
			return nil, err
		}
		pdf.SetX(40)
		_ = pdf.CellWithOption(nil, sec[0], gopdf.CellOption{Align: gopdf.Left})
		if err := pdf.SetFont(family, "", 11); err != nil {
			return nil, err
		}
		pdf.SetY(pdf.GetY() + 16)
		pdf.SetX(40)
		_ = pdf.MultiCellWithOption(&gopdf.Rect{W: 500, H: 60}, sec[1], gopdf.CellOption{Align: gopdf.Left})
	}

	// 关键结果表
	pdf.SetY(pdf.GetY() + 10)
	if err := pdf.SetFont(family, "", 13); err != nil {
		return nil, err
	}
	pdf.SetX(40)
	_ = pdf.CellWithOption(nil, "关键结果", gopdf.CellOption{Align: gopdf.Left})
	if err := pdf.SetFont(family, "", 10); err != nil {
		return nil, err
	}
	pdf.SetY(pdf.GetY() + 16)
	// 表头
	headers := []string{"KR", "初始", "当前", "目标", "进度"}
	widths := []float64{220, 70, 70, 70, 70}
	drawRow(&pdf, 40, headers, widths, true)
	// 数据行
	for _, kr := range r.KRs {
		row := []string{
			trunc(kr.Title, 22, cjk),
			fmt.Sprintf("%g", kr.InitialValue),
			fmt.Sprintf("%g", kr.CurrentValue),
			fmt.Sprintf("%g", kr.TargetValue),
			fmt.Sprintf("%.1f%%", kr.Progress),
		}
		pdf.SetY(pdf.GetY() + 16)
		drawRow(&pdf, 40, row, widths, false)
	}

	return pdf.GetBytesPdfReturnErr()
}

// registerFont 解析并注册字体。返回 family 名与是否为 CJK 字体。
func registerFont(pdf *gopdf.GoPdf, fontPath string, log *zap.Logger) (string, bool, error) {
	// 1) 显式配置路径
	if fontPath != "" {
		if strings.HasSuffix(strings.ToLower(fontPath), ".ttc") {
			log.Warn("pdf font_path is .ttc which gopdf does not support; ignoring", zap.String("path", fontPath))
		} else if data, err := os.ReadFile(fontPath); err == nil {
			if err := pdf.AddTTFFontData("cjk", data); err != nil {
				return "", false, err
			}
			return "cjk", true, nil
		} else {
			log.Warn("pdf font_path unreadable; falling back to search", zap.String("path", fontPath), zap.Error(err))
		}
	}
	// 2) 系统常见 CJK .ttf 搜索
	for _, p := range cjkFontSearchPaths() {
		if strings.HasSuffix(strings.ToLower(p), ".ttc") {
			continue
		}
		if data, err := os.ReadFile(p); err == nil {
			if err := pdf.AddTTFFontData("cjk", data); err != nil {
				return "", false, err
			}
			return "cjk", true, nil
		}
	}
	// 3) 兜底：内嵌 ASCII 字体（中文将显示为 tofu，但 PDF 仍可生成）
	log.Warn("no CJK ttf font found; falling back to embedded ASCII font, Chinese may render as tofu")
	if err := pdf.AddTTFFontData("go", goregular.TTF); err != nil {
		return "", false, err
	}
	return "go", false, nil
}

func cjkFontSearchPaths() []string {
	return []string{
		"/usr/share/fonts/truetype/noto/NotoSansCJKsc-Regular.otf",
		"/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc",
		"/usr/share/fonts/noto-cjk/NotoSansCJKsc-Regular.otf",
		"/System/Library/Fonts/PingFang.ttc",
		"/System/Library/Fonts/Supplemental/Songti.ttc",
		"/Library/Fonts/Arial Unicode.ttf",
		`C:\Windows\Fonts\simhei.ttf`,
		`C:\Windows\Fonts\msyh.ttc`,
		`C:\Windows\Fonts\simsun.ttc`,
	}
}

// drawRow 在指定 x 起点画一行单元格（可选边框）。
func drawRow(pdf *gopdf.GoPdf, x float64, cells []string, widths []float64, border bool) {
	pdf.SetX(x)
	for i, c := range cells {
		opt := gopdf.CellOption{Align: gopdf.Left}
		if border {
			opt.Border = gopdf.AllBorders
		}
		_ = pdf.CellWithOption(&gopdf.Rect{W: widths[i], H: 16}, c, opt)
	}
}

// trunc 按显示宽度近似截断（CJK 字符占 2 宽）。用于防止 KR 标题撑爆表格。
func trunc(s string, maxCJKWidth int, isCJK bool) string {
	if s == "" {
		return "-"
	}
	if !isCJK {
		return s
	}
	w := 0
	out := make([]rune, 0, len(s))
	for _, r := range []rune(s) {
		rw := 1
		if r > 127 {
			rw = 2
		}
		if w+rw > maxCJKWidth {
			out = append(out, '…')
			break
		}
		w += rw
		out = append(out, r)
	}
	if len(out) == 0 {
		return "-"
	}
	return string(out)
}

func scoreStr(p *int) string {
	if p == nil {
		return "未评"
	}
	return fmt.Sprintf("%d/10", *p)
}

func finalStr(v *float64) string {
	if v == nil {
		return "-"
	}
	return fmt.Sprintf("%.2f", *v)
}

// 确保未使用的 import 不会报错（filepath 在搜索路径扩展时可能用到）。
var _ = filepath.Separator