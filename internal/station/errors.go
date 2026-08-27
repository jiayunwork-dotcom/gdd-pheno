package station

import "fmt"

const (
	ErrMissingBase       = "缺少 base_temp（基底温度 Tb，摄氏度）"
	ErrMissingTarget     = "缺少 target_accum（目标积温，摄氏度·日）"
	ErrTargetNotPositive = "target_accum 必须大于 0，当前为 %v"
	ErrEmptyDays         = "days 不能为空（空序列）"
	ErrUnitNotCelsius    = "unit 只支持 celsius（温度单位钉死为摄氏度），收到 %q"
	ErrBadBase           = "base_temp 必须是有限数值，当前为 %v"
	ErrBadCap            = "cap_temp 必须大于 base_temp（或无上限则不填），当前 base=%v cap=%v"
	ErrBadStageTarget    = "阶段 %q 的 target_accum 必须大于 0，当前为 %v"
	ErrNoStages          = "stages 声明了却为空，请至少给出一个阶段"
)

type DayError struct {
	Index int
	Text  string
}

func (e *DayError) Error() string {
	return fmt.Sprintf("第 %d 天: %s", e.Index, e.Text)
}

func DayTmaxBelowTmin(index int, tmax, tmin float64) error {
	return &DayError{
		Index: index,
		Text:  fmt.Sprintf("tmax(%v) < tmin(%v)，最高气温不得低于最低气温", tmax, tmin),
	}
}

func DayNonFinite(index int, tmax, tmin float64) error {
	return &DayError{
		Index: index,
		Text:  fmt.Sprintf("tmax/tmin 必须是有限数值，实际 tmax=%v tmin=%v", tmax, tmin),
	}
}

func StageDuplicate(name string, target float64) error {
	return fmt.Errorf("阶段 %q 与前一阶段目标积温相同(%v)，达标日无法区分", name, target)
}
