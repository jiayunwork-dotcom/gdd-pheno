package gdd

import (
	"fmt"
	"strings"

	"gdd-pheno/internal/station"
)

// Check 是单条交叉规则自查的结果。
type Check struct {
	// Name 是规则名，例如 "Tb 提高后达标更晚"。
	Name string
	// Pass 是该规则在当前算例下是否成立。
	Pass bool
	// Detail 是人类可读的说明。
	Detail string
}

// RunCrossChecks 对算例执行交叉规则自查。
//
// 自查覆盖三条提问规定的规则：
//
//  1. 只把 Tb 提高：每日 GDD 下降或持平、总累计下降、达标日不提前。
//  2. 只把全部气温加 5°C（仍低于 Tc）：每日 GDD 上升或持平、总累计上升。
//  3. 冷于 Tb 的日子加温但不到 Tb：该日累计不变。
//
// 规则 3 需要算例里确实存在冷日；若没有冷日，规则被标记为"无适用
// 数据"（Pass 仍为 true，Detail 注明跳过），避免把无从检验的规则
// 误判为违反。
func RunCrossChecks(st *station.Station) ([]Check, error) {
	if err := station.Validate(st); err != nil {
		return nil, err
	}
	baseRes, err := Compute(st)
	if err != nil {
		return nil, err
	}

	var checks []Check
	checks = append(checks, baseReachabilityCheck(st, baseRes))

	higherBase := st.BaseShift(3.0)
	cb, err := Compute(higherBase.Station)
	if err != nil {
		return nil, err
	}
	checks = append(checks, higherBaseRule(st, baseRes, cb))

	warmed := st.WarmShift(5.0)
	cw, err := Compute(warmed.Station)
	if err != nil {
		return nil, err
	}
	checks = append(checks, warmShiftRule(st, baseRes, cw))

	checks = append(checks, coldDaysRule(st, baseRes))
	return checks, nil
}

// baseReachabilityCheck 报告基线是否达到目标积温。
func baseReachabilityCheck(st *station.Station, res *Result) Check {
	name := "目标积温可达性"
	if res.Achieved() {
		return Check{
			Name:   name,
			Pass:   true,
			Detail: fmt.Sprintf("第 %d 天累计 %g°C·d 达到目标 %g°C·d", res.Reached, res.Total, st.TargetAccum),
		}
	}
	return Check{
		Name:   name,
		Pass:   true,
		Detail: fmt.Sprintf("序列结束时累计 %g°C·d，未达目标 %g°C·d（后续规则跳过达标日比较）",
			res.Total, st.TargetAccum),
	}
}

// higherBaseRule 校验"Tb 提高 → 每日 GDD 不增、总累计下降、达标不提前"。
func higherBaseRule(st *station.Station, base, higher *Result) Check {
	name := "只提高 Tb：每日 GDD 不增、累计下降、达标不提前"
	if len(base.Daily) != len(higher.Daily) {
		return Check{Name: name, Pass: false, Detail: "日数不一致"}
	}
	anyUp := false
	for i := range base.Daily {
		if approxGreater(higher.Daily[i], base.Daily[i]) {
			anyUp = true
			break
		}
	}
	if anyUp {
		return Check{Name: name, Pass: false,
			Detail: "出现 Tb 提高但某日 GDD 反而上升的天，内核不自洽"}
	}
	if !approxLess(higher.Total, base.Total) && !approxEqual(higher.Total, base.Total) {
		return Check{Name: name, Pass: false,
			Detail: fmt.Sprintf("Tb 提高后总累计 %g 未低于基线 %g", higher.Total, base.Total)}
	}
	if base.Achieved() && higher.Achieved() && higher.ReachedDay() < base.ReachedDay() {
		return Check{Name: name, Pass: false,
			Detail: fmt.Sprintf("Tb 提高后达标日 %d 反而早于基线 %d", higher.Reached, base.Reached)}
	}
	return Check{Name: name, Pass: true,
		Detail: fmt.Sprintf("基线达标 %d / 提高后达标 %d，总累计 %g → %g",
			base.Reached, higher.Reached, base.Total, higher.Total)}
}

// warmShiftRule 校验"全部 +5°C → 每日 GDD 不减、总累计上升"。
func warmShiftRule(st *station.Station, base, warmed *Result) Check {
	name := "全部气温 +5°C：每日 GDD 不减、累计上升"
	if len(base.Daily) != len(warmed.Daily) {
		return Check{Name: name, Pass: false, Detail: "日数不一致"}
	}
	anyDown := false
	for i := range base.Daily {
		if approxLess(warmed.Daily[i], base.Daily[i]) {
			anyDown = true
			break
		}
	}
	if anyDown {
		return Check{Name: name, Pass: false,
			Detail: "出现加温但某日 GDD 反而下降的天，内核不自洽"}
	}
	if !approxGreater(warmed.Total, base.Total) {
		return Check{Name: name, Pass: false,
			Detail: fmt.Sprintf("加温后总累计 %g 未高于基线 %g", warmed.Total, base.Total)}
	}
	return Check{Name: name, Pass: true,
		Detail: fmt.Sprintf("总累计 %g → %g（+%g）", base.Total, warmed.Total, warmed.Total-base.Total)}
}

// coldDaysRule 校验"冷日加温但仍低于 Tb → 该日累计不变"。
func coldDaysRule(st *station.Station, base *Result) Check {
	name := "冷日加温不到 Tb：累计不变"
	touched := 0
	changed := 0
	for i, d := range st.Days {
		if base.Daily[i] != 0 {
			continue
		}
		// 找到冷日：原 GDD=0，即平均温度 <= Tb。
		mean := MeanTemp(d, st.CapTemp)
		// 加 2°C 后仍低于 Tb 的日子才能用来检验。
		if mean+2 >= st.BaseTemp {
			continue
		}
		touched++
		warmed := station.DayRecord{Date: d.Date, TMax: d.TMax + 2, TMin: d.TMin + 2}
		if DailyGDD(warmed, st.BaseTemp, st.CapTemp) != 0 {
			changed++
		}
	}
	if touched == 0 {
		return Check{Name: name, Pass: true,
			Detail: "算例中没有可用的冷日（平均温度 +2°C 仍低于 Tb），本条跳过"}
	}
	if changed > 0 {
		return Check{Name: name, Pass: false,
			Detail: fmt.Sprintf("%d 个冷日中 %d 个加温后产生了正 GDD，违反冷日零贡献约定", touched, changed)}
	}
	return Check{Name: name, Pass: true,
		Detail: fmt.Sprintf("抽查 %d 个冷日，加温后累计均不变", touched)}
}

// FormatChecks 渲染自查结果列表为多行文本。
func FormatChecks(checks []Check) string {
	var b strings.Builder
	for _, c := range checks {
		mark := "PASS"
		if !c.Pass {
			mark = "FAIL"
		}
		fmt.Fprintf(&b, "[%s] %s: %s\n", mark, c.Name, c.Detail)
	}
	return b.String()
}
