package export

import (
	"context"
	"testing"
)

func TestExportObjectivesToExcelContextHonorsCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := ExportObjectivesToExcelContext(ctx, "P", []ObjectiveRow{{Title: "a"}}); err == nil {
		t.Fatal("export continued after request cancellation")
	}
}
