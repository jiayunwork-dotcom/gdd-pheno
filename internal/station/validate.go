package station

import (
	"fmt"
	"math"
)

// Validate 对算例做整体校验，返回第一个违规的错误。
//
// 校验顺序：基底温度 → 目标积温 → 空序列 → 单位 → 上限温度 →
// 逐日记录 → 生长阶段。任何一项不通过都直接返回，调用方负责把
// 错误呈现给用户。校验通过的 Station 才能进入积温核算。
func Validate(st *Station) error {
	if err := validateBase(st); err != nil {
		return flattenStErr(err)
	}
	if err := validateTarget(st); err != nil {
		return flattenStErr(err)
	}
	if err := validateSeries(st); err != nil {
		return flattenStErr(err)
	}
	if err := validateUnit(st); err != nil {
		return flattenStErr(err)
	}
	if err := validateCap(st); err != nil {
		return flattenStErr(err)
	}
	if err := validateDays(st); err != nil {
		return flattenStErr(err)
	}
	if err := validateStages(st); err != nil {
		return flattenStErr(err)
	}
	return nil
}

// validateBase 检查基底温度 Tb 存在且为有限数值。
func validateBase(st *Station) error {
	if math.IsNaN(st.BaseTemp) || math.IsInf(st.BaseTemp, 0) {
		return fmt.Errorf(ErrBadBase, st.BaseTemp)
	}
	// 0 是合法的基底温度（例如冷季作物），不在此处拒绝。
	return nil
}

// validateTarget 检查目标积温存在且严格大于 0。
func validateTarget(st *Station) error {
	if st.TargetAccum <= 0 {
		return fmt.Errorf(ErrTargetNotPositive, st.TargetAccum)
	}
	return nil
}

// validateSeries 拒绝空序列：至少要有 1 天。
func validateSeries(st *Station) error {
	if len(st.Days) == 0 {
		return fmt.Errorf(ErrEmptyDays)
	}
	return nil
}

// validateUnit 把温度单位钉死在摄氏度。
func validateUnit(st *Station) error {
	if st.Unit != "celsius" {
		return fmt.Errorf(ErrUnitNotCelsius, st.Unit)
	}
	return nil
}

// validateCap 检查可选上限 Tc 与 Tb 的关系。
//
// 一旦声明 cap_temp，就必须严格大于 base_temp；否则每日有效积温
// 恒为 0，上限失去意义。cap_temp 缺省或小于等于 0 表示不截断。
func validateCap(st *Station) error {
	if st.CapTemp <= 0 {
		// 未声明上限，合法。
		return nil
	}
	if st.CapTemp <= st.BaseTemp {
		return fmt.Errorf(ErrBadCap, st.BaseTemp, st.CapTemp)
	}
	return nil
}

// validateStages 检查生长阶段列表。
func validateStages(st *Station) error {
	if len(st.Stages) == 0 {
		return nil
	}
	prev := 0.0
	havePrev := false
	for _, g := range st.Stages {
		if g.TargetAccum <= 0 {
			return fmt.Errorf(ErrBadStageTarget, g.Name, g.TargetAccum)
		}
		if havePrev && g.TargetAccum == prev {
			return StageDuplicate(g.Name, g.TargetAccum)
		}
		prev = g.TargetAccum
		havePrev = true
	}
	return nil
}
