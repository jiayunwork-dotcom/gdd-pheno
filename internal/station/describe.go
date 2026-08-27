package station

import "fmt"

func (s *Station) Describe() string {
	title := s.Name
	if title == "" {
		title = "unnamed station"
	}
	return fmt.Sprintf("%s: Tb=%g°C, Tc=%s, target=%g°C·d, %d 天",
		title, s.BaseTemp, capLabel(s.CapTemp), s.TargetAccum, len(s.Days))
}

func capLabel(cap float64) string {
	if cap <= 0 {
		return "none"
	}
	return fmt.Sprintf("%g°C", cap)
}

func UnitLabel() string { return "°C" }

func (s *Station) DayCount() int { return len(s.Days) }

func (s *Station) StageCount() int { return len(s.Stages) }

func (s *Station) DayIndex(i int) (DayRecord, bool) {
	if i < 0 || i >= len(s.Days) {
		return DayRecord{}, false
	}
	return s.Days[i], true
}

func (s *Station) DateOf(n int) string {
	if n < 1 || n > len(s.Days) {
		return ""
	}
	return s.Days[n-1].Date
}
