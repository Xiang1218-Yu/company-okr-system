package export

import (
	"bytes"
	"fmt"
	"html/template"
	"strings"
	"time"

	"company-okr-system/internal/models"
)

// ReviewReport 复盘报告数据。
type ReviewReport struct {
	PeriodName     string
	ObjectiveTitle string
	OwnerName      string
	SelfScore      *int
	SelfComment    string
	ManagerScore   *int
	ManagerComment string
	FinalScore     *float64
	Progress       float64
	KRs            []*models.KeyResult
	GeneratedAt    time.Time
}

const reportTmpl = `<!doctype html>
<html lang="zh"><head><meta charset="utf-8">
<title>复盘报告 - {{.ObjectiveTitle}}</title>
<style>
body{font-family:-apple-system,"PingFang SC",Arial,sans-serif;max-width:800px;margin:24px auto;color:#222;line-height:1.6}
h1{font-size:22px;border-bottom:3px solid #4f46e5;padding-bottom:8px}
table{width:100%;border-collapse:collapse;margin:12px 0}
th,td{border:1px solid #ddd;padding:8px;text-align:left;font-size:13px}
th{background:#f5f5f5}
.score{font-size:28px;font-weight:bold;color:#4f46e5}
.label{color:#666;width:120px}
</style></head><body>
<h1>OKR 复盘报告</h1>
<p style="color:#666">周期：{{.PeriodName}} ｜ 生成时间：{{.GeneratedAt.Format "2006-01-02 15:04"}}</p>
<table>
<tr><td class="label">目标</td><td>{{.ObjectiveTitle}}</td></tr>
<tr><td class="label">负责人</td><td>{{.OwnerName}}</td></tr>
<tr><td class="label">完成进度</td><td>{{printf "%.1f" .Progress}}%</td></tr>
<tr><td class="label">自评得分</td><td>{{if .SelfScore}}{{.SelfScore}}/10{{else}}未评{{end}}</td></tr>
<tr><td class="label">上级评分</td><td>{{if .ManagerScore}}{{.ManagerScore}}/10{{else}}未评{{end}}</td></tr>
<tr><td class="label">最终得分</td><td class="score">{{if .FinalScore}}{{printf "%.2f" .FinalScore}}{{else}}-{{end}}</td></tr>
</table>
<h3>自评说明</h3><p>{{.SelfComment}}</p>
<h3>上级评语</h3><p>{{.ManagerComment}}</p>
<h3>关键结果</h3>
<table><tr><th>KR</th><th>初始</th><th>当前</th><th>目标</th><th>进度</th></tr>
{{range .KRs}}<tr><td>{{.Title}}</td><td>{{.InitialValue}}</td><td>{{.CurrentValue}}</td><td>{{.TargetValue}}</td><td>{{printf "%.1f" .Progress}}%</td></tr>{{end}}
</table>
</body></html>`

// RenderReviewReport 渲染复盘报告 HTML（供浏览器打印为 PDF）。
func RenderReviewReport(r ReviewReport) (string, error) {
	t, err := template.New("report").Parse(reportTmpl)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, r); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// JoinSummary 拼接动态摘要（供导出用）。
func JoinSummary(parts []string) string { return strings.Join(parts, "; ") }

// FormatScore 格式化得分。
func FormatScore(v *float64) string {
	if v == nil {
		return "-"
	}
	return fmt.Sprintf("%.2f", *v)
}
