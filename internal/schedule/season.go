package schedule

import (
	"gdd-pheno/internal/gdd"
	"gdd-pheno/internal/station"
)

type Season struct {
	Result *gdd.Result
	Gaps   []station.Gap
}

func NewSeason(res *gdd.Result) *Season {
	return &Season{
		Result: res,
		Gaps:   station.DetectGaps(res.Station.Days),
	}
}

func (s *Season) WithGaps(gaps []station.Gap) *Season {
	s.Gaps = gaps
	return s
}

func (s *Season) HasGaps() bool {
	return len(s.Gaps) > 0
}

func (s *Season) DayCount() int { return s.Result.Station.DayCount() }

func (s *Season) Total() float64 { return s.Result.Total }
