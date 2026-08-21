package okrutil

import (
	"testing"
	"time"
)

func TestParseBusinessDateBusinessMidnight(t *testing.T) {
	// end_date 以 DATE 形式存储为 "2026-09-30"；解析须落在业务时区当日零点，
	// 而非 UTC 零点（否则在上海时区已是当日 08:00，边界漂移 8 小时）。
	got := ParseBusinessDate("2026-09-30")
	want := time.Date(2026, 9, 30, 0, 0, 0, 0, businessLocation)
	if !got.Equal(want) {
		t.Fatalf("ParseBusinessDate = %v (loc %s), want %v", got, got.Location(), want)
	}
	if got.Location() != businessLocation {
		t.Fatalf("parsed date location = %s, want business location", got.Location())
	}
}

func TestParseBusinessDateTrimsTimeComponent(t *testing.T) {
	// SQLite 偶发把 DATE 回读为带时间的字符串，仅取日期部分对齐到业务零点。
	got := ParseBusinessDate("2026-09-30 12:34:56")
	want := time.Date(2026, 9, 30, 0, 0, 0, 0, businessLocation)
	if !got.Equal(want) {
		t.Fatalf("ParseBusinessDate(带时间) = %v, want %v", got, want)
	}
}

func TestParseBusinessDateEmpty(t *testing.T) {
	got := ParseBusinessDate("")
	if !got.IsZero() {
		t.Fatalf("empty parse = %v, want zero", got)
	}
}

// endOfDayEnd 是结束日；整个结束日当天周期都有效，仅越过次日零点才过期。
func endOfDayEnd(year, month, day int) time.Time {
	return time.Date(year, time.Month(month), day, 0, 0, 0, 0, businessLocation)
}

func TestEndOfDayIsNextMidnight(t *testing.T) {
	end := endOfDayEnd(2026, 9, 30)
	got := EndOfDay(end)
	want := time.Date(2026, 10, 1, 0, 0, 0, 0, businessLocation)
	if !got.Equal(want) {
		t.Fatalf("EndOfDay = %v, want next midnight %v", got, want)
	}
}

func TestExpiryAcrossBusinessDayBoundary(t *testing.T) {
	// 通过 periodExpiredAt 语义（由 EndOfDay 表达）覆盖结束日边界的各时刻。
	end := ParseBusinessDate("2026-08-21")
	cases := []struct {
		name string
		now  time.Time
		want bool // 是否已过期（可归档）
	}{
		{"结束日 00:01 当天开始", time.Date(2026, 8, 21, 0, 1, 0, 0, businessLocation), false},
		{"结束日 23:59 当天结束", time.Date(2026, 8, 21, 23, 59, 59, 0, businessLocation), false},
		{"结束日次日 00:00", time.Date(2026, 8, 22, 0, 0, 0, 0, businessLocation), true},
		{"结束日次日 09:00", time.Date(2026, 8, 22, 9, 0, 0, 0, businessLocation), true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := !c.now.Before(EndOfDay(end))
			if got != c.want {
				t.Fatalf("expired = %v, want %v", got, c.want)
			}
		})
	}
}

// 同一业务日以不同宿主时区观察，过期结论必须一致——过期由业务时区日历决定，
// 而非宿主本地时间。
func TestExpiryInvariantAcrossHostTimezones(t *testing.T) {
	end := ParseBusinessDate("2026-08-21")
	endOfDay := EndOfDay(end)

	utc8am := time.Date(2026, 8, 21, 8, 0, 0, 0, time.UTC) // 业务时区 16:00，结束日当天
	if utc8am.Before(endOfDay) != true {                   // 仍在结束日 → 未过期
		t.Fatal("UTC 08:00 (业务 16:00) 应未过期")
	}

	utc17 := time.Date(2026, 8, 21, 17, 0, 0, 0, time.UTC) // 业务时区次日 01:00，已过期
	if utc17.Before(endOfDay) != false {
		t.Fatal("UTC 17:00 (业务次日 01:00) 应已过期")
	}
}
