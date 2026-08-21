package okrutil

import "time"

// businessLocation 是业务日所依据的时区。周期起止日期属于“业务日”而非绝对时刻，
// 其解析、过期判断与调度必须在同一时区内完成；否则跨时区比较会让结束日边界
// 相对业务日发生偏移（例如按 UTC 零点解析结束日，在上海时区已是当日 08:00，
// 从而在结束日当天就把周期当作已过期提前归档）。
var businessLocation = func() *time.Location {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		return time.UTC
	}
	return loc
}()

// BusinessLocation 返回业务日所依据的时区。调度器与周期日期解析共用之，
// 保证“结束日”这一概念在解析、过期判断与调度更新之间语义一致。
func BusinessLocation() *time.Location { return businessLocation }

// ParseBusinessDate 将 YYYY-MM-DD 形式的日期字符串解析为业务时区当日零点。
//
// 周期的 start_date / end_date 是 DATE（业务日），不是绝对时刻。返回业务时区
// 零点意味着该日的“结束时刻”落在次日凌晨，过期判断可据此把整个结束日都视为
// 仍然有效——与调度器在业务时区计算的 now 比较时不存在跨时区漂移。
//
// 输入若携带时间分量（如 "2026-09-30 00:00:00"），仅取其日期部分按业务时区对齐。
// 无法解析时返回零值（调用方自行处理）。
func ParseBusinessDate(s string) time.Time {
	if s == "" {
		return time.Time{}
	}
	// DATE 列从 SQLite 读回通常为 "2006-01-02"；兼容偶发的时间分量，只取前 10 位。
	if len(s) >= 10 {
		t, err := time.ParseInLocation("2006-01-02", s[:10], businessLocation)
		if err == nil {
			return t
		}
	}
	// 回退：尝试以业务时区解析常见日期/时间布局（仅日期时同样落在业务时区零点）。
	for _, layout := range []string{
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05Z",
		"2006-01-02T15:04:05",
		time.RFC3339,
		"2006-01-02",
	} {
		if t, err := time.ParseInLocation(layout, s, businessLocation); err == nil {
			// 若布局本身只含日期，ParseInLocation 已置于零点；含时间者取其日期归零，
			// 让 DATE 语义统一为“当日零点”。
			if layout == "2006-01-02" {
				return t
			}
			return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, businessLocation)
		}
	}
	return time.Time{}
}

// EndOfDay 返回 d 所在业务日的“结束时刻”——即次日零点（不含）。
// 周期在结束日当天有效，仅在越过该时刻之后才视为过期。
func EndOfDay(d time.Time) time.Time {
	t := d.In(businessLocation)
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, businessLocation).
		AddDate(0, 0, 1)
}
