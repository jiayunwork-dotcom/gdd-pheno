package station

import "fmt"

// 校验失败时向用户展示的错误文案。这些文案是公开契约的一部分：
// 非法输入一律以这些文案（或带上下文的变体）写入 stderr 并返回非零
// 退出码，绝不静默给出数值。
const (
	// ErrMissingBase 表示没有提供基底温度 Tb。
	ErrMissingBase = "缺少 base_temp（基底温度 Tb，摄氏度）"
	// ErrMissingTarget 表示没有提供目标积温。
	ErrMissingTarget = "缺少 target_accum（目标积温，摄氏度·日）"
	// ErrTargetNotPositive 表示目标积温非正。
	ErrTargetNotPositive = "target_accum 必须大于 0，当前为 %v"
	// ErrEmptyDays 表示逐日记录为空序列。
	ErrEmptyDays = "days 不能为空（空序列）"
	// ErrUnitNotCelsius 表示温度单位不是 celsius。
	ErrUnitNotCelsius = "unit 只支持 celsius（温度单位钉死为摄氏度），收到 %q"
	// ErrBadBase 表示基底温度不是有限数值。
	ErrBadBase = "base_temp 必须是有限数值，当前为 %v"
	// ErrBadCap 表示上限温度与基底温度关系非法。
	ErrBadCap = "cap_temp 必须大于 base_temp（或无上限则不填），当前 base=%v cap=%v"
	// ErrBadStageTarget 表示生长阶段的目标积温非正。
	ErrBadStageTarget = "阶段 %q 的 target_accum 必须大于 0，当前为 %v"
	// ErrNoStages 表示 stages 为空数组（既然声明了就要至少一个）。
	ErrNoStages = "stages 声明了却为空，请至少给出一个阶段"
)

// DayError 表示某个具体日记录非法，携带 1 起始的天序号。
type DayError struct {
	Index int    // 1 起始的天序号
	Text  string // 错误描述
}

// Error 实现 error 接口。
func (e *DayError) Error() string {
	return fmt.Sprintf("第 %d 天: %s", e.Index, e.Text)
}

// DayTmaxBelowTmin 生成最高气温低于最低气温的错误文案。
func DayTmaxBelowTmin(index int, tmax, tmin float64) error {
	return &DayError{
		Index: index,
		Text:  fmt.Sprintf("tmax(%v) < tmin(%v)，最高气温不得低于最低气温", tmax, tmin),
	}
}

// DayNonFinite 生成气温不是有限数值的错误文案。
func DayNonFinite(index int, tmax, tmin float64) error {
	return &DayError{
		Index: index,
		Text:  fmt.Sprintf("tmax/tmin 必须是有限数值，实际 tmax=%v tmin=%v", tmax, tmin),
	}
}

// StageDuplicate 生成阶段目标积温重复的错误文案。
func StageDuplicate(name string, target float64) error {
	return fmt.Errorf("阶段 %q 与前一阶段目标积温相同(%v)，达标日无法区分", name, target)
}
