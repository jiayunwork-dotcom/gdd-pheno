package station

import (
	"fmt"
	"time"
)

// Gap 表示逐日序列中的一段日期缺口。
//
// 缺口的存在意味着序列并不连续：用户在缺口期间没有观测数据。
// 核算仍然按已给出的天累计，但会把缺口如实标记出来，绝不把
// 缺失的日子插成 0 然后声称完整季。
type Gap struct {
	// After 是缺口之前的最后一个观测日期。
	After time.Time
	// Before 是缺口之后的第一个观测日期。
	Before time.Time
	// MissingDays 是缺口内缺失的自然日数。
	MissingDays int
}

// String 渲染缺口描述，例如 "2024-04-06 至 2024-04-09 缺 3 天"。
func (g Gap) String() string {
	return fmt.Sprintf("%s 至 %s 缺 %d 天",
		g.After.Format("2006-01-02"), g.Before.Format("2006-01-02"), g.MissingDays)
}

// DetectGaps 检测逐日记录中的日期缺口。
//
// 只有当连续两天都提供可解析日期时才会判断连续性；任何一天缺少
// 日期或日期非法都会让该处无法判断，缺口从略（不再额外报错）。
// 返回的缺口按时间顺序排列。
func DetectGaps(days []DayRecord) []Gap {
	var gaps []Gap
	for i := 0; i+1 < len(days); i++ {
		t0, err0 := days[i].ParseDate()
		if err0 != nil {
			continue
		}
		t1, err1 := days[i+1].ParseDate()
		if err1 != nil {
			continue
		}
		diff := t1.Sub(t0)
		if diff <= 0 {
			// 日期未递增：不做缺口判断，交给校验层处理。
			continue
		}
		daysApart := int(diff.Hours()/24) - 1
		if daysApart > 0 {
			gaps = append(gaps, Gap{After: t0, Before: t1, MissingDays: daysApart})
		}
	}
	return gaps
}

// HasGaps 报告序列是否存在日期缺口。
func HasGaps(days []DayRecord) bool {
	return len(DetectGaps(days)) > 0
}

// DatesAscending 检查所有可解析日期是否严格递增。
//
// 严格递增用于确认逐日记录按时间顺序排列；日期缺失的天跳过不判。
// 校验层调用它拒绝乱序序列，因为乱序会把累计和达标日算错。
func DatesAscending(days []DayRecord) error {
	last := time.Time{}
	haveLast := false
	for i, d := range days {
		t, err := d.ParseDate()
		if err != nil {
			continue
		}
		if haveLast && !t.After(last) {
			return fmt.Errorf("第 %d 天日期(%s) 未严格递增，序列须按时间顺序排列",
				i+1, d.Date)
		}
		last = t
		haveLast = true
	}
	return nil
}
