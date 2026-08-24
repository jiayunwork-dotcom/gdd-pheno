package station

import "fmt"

// Describe 生成算例的一句话摘要，用于报表标题与自查输出。
//
// 例如："maize-tb10: Tb=10°C, Tc=30°C, target=150°C·d, 30 天, 3 阶段"。
func (s *Station) Describe() string {
	title := s.Name
	if title == "" {
		title = "unnamed station"
	}
	return fmt.Sprintf("%s: Tb=%g°C, Tc=%s, target=%g°C·d, %d 天",
		title, s.BaseTemp, capLabel(s.CapTemp), s.TargetAccum, len(s.Days))
}

// capLabel 把可选上限格式化为显示文本；未声明时显示 "none"。
func capLabel(cap float64) string {
	if cap <= 0 {
		return "none"
	}
	return fmt.Sprintf("%g°C", cap)
}

// UnitLabel 返回温度单位的显示标签。单位钉死为摄氏度。
func UnitLabel() string { return "°C" }

// DayCount 返回逐日记录天数。
func (s *Station) DayCount() int { return len(s.Days) }

// StageCount 返回生长阶段数量。
func (s *Station) StageCount() int { return len(s.Stages) }

// DayIndex 返回 1 起始的天序号对应的记录；越界返回零值与 false。
func (s *Station) DayIndex(i int) (DayRecord, bool) {
	if i < 0 || i >= len(s.Days) {
		return DayRecord{}, false
	}
	return s.Days[i], true
}

// DateOf 返回第 n 天（1 起始）的观测日期；无日期时返回空串。
func (s *Station) DateOf(n int) string {
	if n < 1 || n > len(s.Days) {
		return ""
	}
	return s.Days[n-1].Date
}
