package scheduler

import (
	"testing"
	"time"
)

func TestPeriodEndDateNotExpiredAtStartOfDay(t *testing.T) {
	end := time.Date(2026, 8, 21, 0, 0, 0, 0, time.UTC)
	now := time.Date(2026, 8, 21, 0, 1, 0, 0, time.UTC)
	if periodExpiredAt(now, end) {
		t.Fatal("period archived at beginning of its end date")
	}
}
