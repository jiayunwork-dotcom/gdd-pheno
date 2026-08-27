package station

import "time"

type Station struct {
	Name        string
	Unit        string
	BaseTemp    float64
	CapTemp     float64
	TargetAccum float64
	Days        []DayRecord
	Stages      []GrowthStage
}

type DayRecord struct {
	Date string
	TMax float64
	TMin float64
}

type GrowthStage struct {
	Name        string
	TargetAccum float64
}

func (s *Station) Equal(other *Station) bool {
	if s == nil || other == nil {
		return s == other
	}
	if s.Name != other.Name || s.Unit != other.Unit ||
		s.BaseTemp != other.BaseTemp || s.CapTemp != other.CapTemp ||
		s.TargetAccum != other.TargetAccum ||
		len(s.Days) != len(other.Days) || len(s.Stages) != len(other.Stages) {
		return false
	}
	for i := range s.Days {
		if s.Days[i] != other.Days[i] {
			return false
		}
	}
	for i := range s.Stages {
		if s.Stages[i] != other.Stages[i] {
			return false
		}
	}
	return true
}

func (d DayRecord) HasDate() bool {
	_, err := d.ParseDate()
	return err == nil
}

func (d DayRecord) ParseDate() (time.Time, error) {
	if d.Date == "" {
		return time.Time{}, &DateError{Detail: "未提供日期"}
	}
	t, err := time.Parse("2006-01-02", d.Date)
	if err != nil {
		return time.Time{}, &DateError{Detail: "日期格式须为 YYYY-MM-DD，实际为 " + d.Date}
	}
	return t, nil
}

type DateError struct {
	Detail string
}

func (e *DateError) Error() string { return "日期错误: " + e.Detail }
