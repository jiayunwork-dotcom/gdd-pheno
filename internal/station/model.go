// Package station 定义作物物候积温算例的输入模型：站点参数、
// 逐日气温记录、可选生长阶段，以及 JSON 加载与逐项校验。
//
// 温度单位钉死为摄氏度（celsius），不提供任何换算路径；
// 基底温度 Tb 是每日有效积温的门槛，目标积温必须为正。
package station

import "time"

// Station 是一份完整的物候积温算例。
//
// 它描述一段从某日开始逐日观测的气象序列：每天记录当日最高气温
// TMax 与最低气温 TMin（均以摄氏度计）。BaseTemp 是作物生长下限
// 温度 Tb，日平均温度低于 Tb 的日子积温贡献为 0；CapTemp 是可选
// 的上限温度 Tc，超过 Tc 的极端高温按 Tc 计入，避免把热害算进
// 有效积温。TargetAccum 是目标积温，累计达到该值才报告物候点。
type Station struct {
	// Name 是算例名称，仅用于报告标题，可空。
	Name string
	// Unit 是温度单位，只接受 "celsius"（缺省同值）。
	Unit string
	// BaseTemp 是基底温度 Tb，摄氏度。
	BaseTemp float64
	// CapTemp 是可选上限 Tc；小于等于 0 表示不截断。
	CapTemp float64
	// TargetAccum 是目标积温（摄氏度·日），必须严格大于 0。
	TargetAccum float64
	// Days 是逐日气温记录，按下发顺序排列，不能为空。
	Days []DayRecord
	// Stages 是可选的生长阶段列表，按目标积温升序排列。
	Stages []GrowthStage
}

// DayRecord 是某一天的最高与最低气温。
//
// TMax 与 TMin 均以摄氏度计。TMax 必须不小于 TMin，
// 否则该记录非法。Date 是可选的观测日期（YYYY-MM-DD），
// 提供日期时可用于相邻日期连续性与缺口检测。
type DayRecord struct {
	// Date 是观测日期，形如 2006-01-02；可空。
	Date string
	// TMax 是当日最高气温，摄氏度。
	TMax float64
	// TMin 是当日最低气温，摄氏度。
	TMin float64
}

// GrowthStage 是一个生长阶段。
//
// 每个阶段有一个阶段名与一个该阶段所需的累计积温目标。
// TargetAccum 必须为正，且建议按目标积温升序排列，否则
// 达标日预测会退化为排序后取第一个可达目标。
type GrowthStage struct {
	// Name 是阶段名，例如 emergence / silking。
	Name string
	// TargetAccum 是该阶段所需的累计积温（摄氏度·日）。
	TargetAccum float64
}

// Equal 逐字段比较两份算例，供测试与自查使用。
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

// HasDate 报告该日记录是否带有可解析的观测日期。
func (d DayRecord) HasDate() bool {
	_, err := d.ParseDate()
	return err == nil
}

// ParseDate 解析观测日期；未提供或格式非 YYYY-MM-DD 时报错。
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

// DateError 表示观测日期缺失或格式非法。
type DateError struct {
	Detail string
}

// Error 实现 error 接口。
func (e *DateError) Error() string { return "日期错误: " + e.Detail }
