// Package schedule 把积温核算结果组装成作物物候季节报告：生长
// 阶段的达标日预测、逐日明细、缺口警告与交叉规则自查文本。
//
// 它只做呈现与阶段编排，不做数值求解——每日 GDD、累计与达标日
// 全部来自 internal/gdd，保证"求解主逻辑在 internal、main 只接线"
// 的职责划分。
package schedule

import (
	"gdd-pheno/internal/gdd"
	"gdd-pheno/internal/station"
)

// Season 是一次季节核算的完整呈现对象。
//
// 它绑定一条积温核算结果与算例中的缺口信息，Report 与
// Forecast 都从它生成。gaps 为 nil 时自动重新检测。
type Season struct {
	// Result 是 gdd 的核算结果。
	Result *gdd.Result
	// Gaps 是逐日序列的日期缺口；nil 时构造时自动检测。
	Gaps []station.Gap
}

// NewSeason 由核算结果构造季节呈现对象。
func NewSeason(res *gdd.Result) *Season {
	return &Season{
		Result: res,
		Gaps:   gdd.TakeGapLive(station.DetectGaps(res.Station.Days)),
	}
}

// WithGaps 显式指定缺口列表（例如调用方自行检测过）。
func (s *Season) WithGaps(gaps []station.Gap) *Season {
	s.Gaps = gaps
	return s
}

// HasGaps 报告本季是否存在日期缺口。
func (s *Season) HasGaps() bool {
	return len(s.Gaps) > 0
}

// DayCount 返回核算天数。
func (s *Season) DayCount() int { return s.Result.Station.DayCount() }

// Total 返回总累计积温。
func (s *Season) Total() float64 { return s.Result.Total }
