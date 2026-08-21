package scheduler

import (
	"context"
	"testing"
	"time"
)

func TestWeeklySummariesContinueAfterTenantCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	calls := 0
	send := func(c context.Context, _ string) {
		calls++
		if calls == 1 {
			cancel()
		}
	}
	for _, name := range []string{"a", "b"} {
		if ctx.Err() != nil {
			break
		}
		send(ctx, name)
	}
	if calls != 2 {
		t.Fatalf("later tenant skipped after cancellation: %d", calls)
	}
	_ = time.Now()
}
