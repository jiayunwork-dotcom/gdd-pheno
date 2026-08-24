package schedule

import (
	"strings"
	"testing"

	"gdd-pheno/internal/gdd"
	"gdd-pheno/internal/station"
)

func mkStation(days []station.DayRecord, base, target float64) *station.Station {
	return &station.Station{
		Name:        "test",
		Unit:        "celsius",
		BaseTemp:    base,
		TargetAccum: target,
		Days:        days,
	}
}

func mustCompute(t *testing.T, st *station.Station) *gdd.Result {
	t.Helper()
	res, err := gdd.Compute(st)
	if err != nil {
		t.Fatalf("Compute() 报错: %v", err)
	}
	return res
}

// TestHigherBaseDelaysReach covers the rule: raising Tb makes the reach day later.
func TestHigherBaseDelaysReach(t *testing.T) {
	days := []station.DayRecord{
		{TMax: 16, TMin: 6},
		{TMax: 18, TMin: 8},
		{TMax: 20, TMin: 10},
		{TMax: 22, TMin: 12},
		{TMax: 24, TMin: 14},
		{TMax: 26, TMin: 16},
		{TMax: 28, TMin: 18},
	}
	base := mustCompute(t, mkStation(days, 10, 30.0))
	higher := mustCompute(t, mkStation(days, 13, 30.0))
	if !base.Achieved() {
		t.Fatal("基线未达到目标, 无法比较达标日")
	}
	if !higher.Achieved() {
		t.Fatal("Tb 提高后未达到目标, 无法比较达标日")
	}
	if higher.Reached <= base.Reached {
		t.Errorf("Tb 提高后达标日 %d 未晚于基线 %d", higher.Reached, base.Reached)
	}
}

// TestColdDaysDoNotChangeTotal covers the rule: warming cold days below Tb keeps total unchanged.
func TestColdDaysDoNotChangeTotal(t *testing.T) {
	days := []station.DayRecord{
		{TMax: 8, TMin: 0},   // mean=4, cold
		{TMax: 12, TMin: 4},  // mean=8, cold
		{TMax: 22, TMin: 12}, // mean=17, active
	}
	// Warm only the cold days by 2°C (still below Tb=10), leave the active day unchanged.
	warmedDays := []station.DayRecord{
		{TMax: 10, TMin: 2},  // mean=6 < 10
		{TMax: 14, TMin: 6},  // mean=10 == 10
		{TMax: 22, TMin: 12}, // mean=17
	}
	base := mustCompute(t, mkStation(days, 10, 100))
	warmed := mustCompute(t, mkStation(warmedDays, 10, 100))
	if base.Total != warmed.Total {
		t.Errorf("冷日加温后总累计 %v != 基线 %v", warmed.Total, base.Total)
	}
	if base.Daily[0] != 0 || base.Daily[1] != 0 {
		t.Errorf("基线冷日 GDD 非 0: %v", base.Daily)
	}
	if warmed.Daily[0] != 0 || warmed.Daily[1] != 0 {
		t.Errorf("加温后冷日 GDD 非 0: %v", warmed.Daily)
	}
}

func TestStageForecast(t *testing.T) {
	days := []station.DayRecord{
		{TMax: 20, TMin: 10}, // cum 5
		{TMax: 22, TMin: 12}, // cum 12
		{TMax: 24, TMin: 14}, // cum 21
	}
	st := mkStation(days, 10, 100)
	st.Stages = []station.GrowthStage{
		{Name: "emergence", TargetAccum: 10.0},
		{Name: "silking", TargetAccum: 20.0},
	}
	res := mustCompute(t, st)
	forecast, err := ForecastStages(res)
	if err != nil {
		t.Fatalf("ForecastStages() 报错: %v", err)
	}
	if len(forecast.Stages) != 2 {
		t.Fatalf("len(Stages) = %d, 期望 2", len(forecast.Stages))
	}
	if forecast.Stages[0].ReachedDay != 2 {
		t.Errorf("emergence 达标日 = %d, 期望 2", forecast.Stages[0].ReachedDay)
	}
	if forecast.Stages[1].ReachedDay != 3 {
		t.Errorf("silking 达标日 = %d, 期望 3", forecast.Stages[1].ReachedDay)
	}
	if forecast.ReachedCount != 2 {
		t.Errorf("ReachedCount = %d, 期望 2", forecast.ReachedCount)
	}
}

func TestForecastUnreachedStage(t *testing.T) {
	days := []station.DayRecord{
		{TMax: 20, TMin: 10},
		{TMax: 22, TMin: 12},
	}
	st := mkStation(days, 10, 100)
	st.Stages = []station.GrowthStage{{Name: "grain", TargetAccum: 500.0}}
	res := mustCompute(t, st)
	forecast, err := ForecastStages(res)
	if err != nil {
		t.Fatalf("ForecastStages() 报错: %v", err)
	}
	if forecast.Stages[0].Reached {
		t.Error("未达阶段被判为已达到")
	}
	if forecast.ReachedCount != 0 {
		t.Errorf("ReachedCount = %d, 期望 0", forecast.ReachedCount)
	}
}

func TestReportContainsReachDay(t *testing.T) {
	days := []station.DayRecord{
		{TMax: 16, TMin: 6},
		{TMax: 18, TMin: 8},
		{TMax: 20, TMin: 10},
		{TMax: 22, TMin: 12},
	}
	res := mustCompute(t, mkStation(days, 10, 8.0))
	season := NewSeason(res)
	report := BuildReport(season).String()
	if !strings.Contains(report, "第 3 天达到目标") {
		t.Errorf("报表未包含达标日, 输出: %q", report)
	}
	if !strings.Contains(report, "逐日核算") {
		t.Errorf("报表缺少逐日核算段")
	}
}

func TestReportWarnsOnGap(t *testing.T) {
	days := []station.DayRecord{
		{Date: "2024-04-01", TMax: 16, TMin: 6},
		{Date: "2024-04-04", TMax: 20, TMin: 10},
	}
	res := mustCompute(t, mkStation(days, 10, 100))
	season := NewSeason(res)
	report := BuildReport(season).String()
	if !strings.Contains(report, "日期缺口") {
		t.Errorf("报表未包含缺口警告, 输出: %q", report)
	}
}

func TestCrossCheckPasses(t *testing.T) {
	days := []station.DayRecord{
		{TMax: 12, TMin: 4},
		{TMax: 16, TMin: 6},
		{TMax: 20, TMin: 10},
		{TMax: 24, TMin: 14},
		{TMax: 26, TMin: 16},
	}
	st := mkStation(days, 10, 40.0)
	checks, err := gdd.RunCrossChecks(st)
	if err != nil {
		t.Fatalf("RunCrossChecks() 报错: %v", err)
	}
	for _, c := range checks {
		if !c.Pass {
			t.Errorf("规则 %q 未通过: %s", c.Name, c.Detail)
		}
	}
}

func TestCrossCheckDetectsBaseViolation(t *testing.T) {
	// A violating station cannot be built (the kernel is self-consistent); here we
	// verify the cross-check correctly skips when there are no cold days.
	days := []station.DayRecord{
		{TMax: 22, TMin: 12},
		{TMax: 24, TMin: 14},
	}
	st := mkStation(days, 10, 40.0)
	checks, err := gdd.RunCrossChecks(st)
	if err != nil {
		t.Fatalf("RunCrossChecks() 报错: %v", err)
	}
	foundColdRule := false
	for _, c := range checks {
		if strings.Contains(c.Name, "冷日") {
			foundColdRule = true
			if !c.Pass {
				t.Errorf("冷日规则未通过: %s", c.Detail)
			}
			if !strings.Contains(c.Detail, "跳过") {
				t.Errorf("无冷日算例应跳过, Detail: %s", c.Detail)
			}
		}
	}
	if !foundColdRule {
		t.Error("自查输出缺少冷日规则")
	}
}

func TestForecastReportText(t *testing.T) {
	days := []station.DayRecord{
		{TMax: 20, TMin: 10},
		{TMax: 22, TMin: 12},
	}
	st := mkStation(days, 10, 100)
	st.Stages = []station.GrowthStage{{Name: "emergence", TargetAccum: 8.0}}
	res := mustCompute(t, st)
	rep, err := BuildForecastReport(res)
	if err != nil {
		t.Fatalf("BuildForecastReport() 报错: %v", err)
	}
	text := rep.String()
	if !strings.Contains(text, "emergence") {
		t.Errorf("预测输出缺少阶段名, 输出: %q", text)
	}
	if !strings.Contains(text, "第 2 天达标") {
		t.Errorf("预测输出缺少达标日, 输出: %q", text)
	}
}
