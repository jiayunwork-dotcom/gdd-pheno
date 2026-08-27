package gdd

import (
	"strconv"

	"gdd-pheno/internal/station"
)

type Step struct {
	Index      int
	Date       string
	MeanTemp   float64
	GDD        float64
	Cumulative float64
}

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

type ErrLengthMismatch struct {
	Want     int
	GotDaily int
	GotCum   int
}

func (e ErrLengthMismatch) Error() string {
	return "内部错误: 日数不一致（days=" + strconv.Itoa(e.Want) +
		" daily=" + strconv.Itoa(e.GotDaily) + " cum=" + strconv.Itoa(e.GotCum) + "）"
}
