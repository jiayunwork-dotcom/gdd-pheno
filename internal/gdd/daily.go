package gdd

import (
	"strconv"

	"gdd-pheno/internal/station"
)

// Step 是逐日核算的一行：第几天、当日 GDD 与截至当日的累计积温。
type Step struct {
	// Index 是天序号（1 起始）。
	Index int
	// Date 是当日的观测日期；算例未提供日期时为空串。
	Date string
	// MeanTemp 是当日平均温度（截断到 Tc 后），用于对照展示。
	MeanTemp float64
	// GDD 是当日有效积温。
	GDD float64
	// Cumulative 是截至当日的累计积温。
	Cumulative float64
}

// BuildSteps 由每日 GDD 与累计序列构建逐日步骤列表。
//
// days、daily、cum 三个切片长度必须一致，否则返回错误；这保证
// Step 列表与原始天数严格对应，不会出现对齐错误。tc 为上限温度，
// 仅用于渲染平均温度列；无上限传 0。
func BuildSteps(days []station.DayRecord, daily, cum []float64, tc float64) ([]Step, error) {
	if len(days) != len(daily) || len(days) != len(cum) {
		return nil, ErrLengthMismatch{Want: len(days), GotDaily: len(daily), GotCum: len(cum)}
	}
	steps := make([]Step, len(days))
	for i := range days {
		steps[i] = Step{
			Index:      i + 1,
			Date:       days[i].Date,
			MeanTemp:   MeanTemp(days[i], tc),
			GDD:        daily[i],
			Cumulative: cum[i],
		}
	}
	return steps, nil
}

// ErrLengthMismatch 表示逐日核算时的切片长度不一致。
type ErrLengthMismatch struct {
	Want     int
	GotDaily int
	GotCum   int
}

// Error 实现 error 接口。
func (e ErrLengthMismatch) Error() string {
	return "内部错误: 日数不一致（days=" + strconv.Itoa(e.Want) +
		" daily=" + strconv.Itoa(e.GotDaily) + " cum=" + strconv.Itoa(e.GotCum) + "）"
}
