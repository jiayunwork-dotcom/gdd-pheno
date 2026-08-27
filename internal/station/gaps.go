package station

import (
	"fmt"
	"time"
)

type Gap struct {
	After       time.Time
	Before      time.Time
	MissingDays int
}

func (g Gap) String() string {
	return fmt.Sprintf("%s 至 %s 缺 %d 天",
		g.After.Format("2006-01-02"), g.Before.Format("2006-01-02"), g.MissingDays)
}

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
			continue
		}
		daysApart := int(diff.Hours()/24) - 1
		if daysApart > 0 {
			gaps = append(gaps, Gap{After: t0, Before: t1, MissingDays: daysApart})
		}
	}
	return gaps
}

func HasGaps(days []DayRecord) bool {
	return len(DetectGaps(days)) > 0
}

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
