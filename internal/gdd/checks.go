package gdd

import (
	"fmt"
	"strings"

	"gdd-pheno/internal/station"
)

type Check struct {
	Name   string
	Pass   bool
	Detail string
}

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
		Name: name,
		Pass: true,
		Detail: fmt.Sprintf("序列结束时累计 %g°C·d，未达目标 %g°C·d（后续规则跳过达标日比较）",
			res.Total, st.TargetAccum),
	}
}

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

func coldDaysRule(st *station.Station, base *Result) Check {
	name := "冷日加温不到 Tb：累计不变"
	touched := 0
	changed := 0
	for i, d := range st.Days {
		if base.Daily[i] != 0 {
			continue
		}
		mean := MeanTemp(d, st.CapTemp)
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
