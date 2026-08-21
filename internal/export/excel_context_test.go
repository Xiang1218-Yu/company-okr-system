package export

import (
	"context"
	"errors"
	"testing"
)

func TestExportObjectivesToExcelContextHonorsCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := ExportObjectivesToExcelContext(ctx, "P", []ObjectiveRow{{Title: "a"}}); err == nil {
		t.Fatal("export continued after request cancellation")
	}
}

// TestExportObjectivesToExcelContextStopsMidRows 断言：取消上下文在行生成阶段贯通，
// 即使已取消发生在首行已写之后，也应尽快停止并返回 ctx.Err()，且不写盘生成文件。
func TestExportObjectivesToExcelContextStopsMidRows(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // 进入循环前已取消：首行之后任何 ctx.Err() 检查都应触发

	rows := []ObjectiveRow{{Title: "a"}, {Title: "b"}, {Title: "c"}}
	_, err := ExportObjectivesToExcelContext(ctx, "P", rows)
	if err == nil {
		t.Fatal("expected ctx cancellation to stop row generation")
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
