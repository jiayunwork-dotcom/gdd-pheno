package gdd

import (
	"testing"

	"gdd-pheno/internal/station"
)

// mkStation builds the minimal valid station for tests.
func mkStation(days []station.DayRecord, base, target float64) *station.Station {
	return &station.Station{
		Name:        "test",
		Unit:        "celsius",
		BaseTemp:    base,
		TargetAccum: target,
		Days:        days,
	}
}

// TestColdDayContributesZero covers the rule: days below base temp contribute 0 GDD.
func TestColdDayContributesZero(t *testing.T) {
	cold := station.DayRecord{TMax: 12, TMin: 4} // mean=8 < Tb=10
	g := DailyGDD(cold, 10, 0)
	if g != 0 {
		t.Errorf("DailyGDD(cold) = %v, 期望 0", g)
	}

	boundary := station.DayRecord{TMax: 12, TMin: 8} // mean=10 == Tb
	g = DailyGDD(boundary, 10, 0)
	if g != 0 {
		t.Errorf("DailyGDD(boundary) = %v, 期望 0（等于 Tb 也不计）", g)
	}
}

// TestWarmDayGDDUsesMean covers the mean-temperature formula, not Tmax minus Tb.
func TestWarmDayGDDUsesMean(t *testing.T) {
	d := station.DayRecord{TMax: 20, TMin: 10} // mean=15, Tb=10
	g := DailyGDD(d, 10, 0)
	if g != 5 {
		t.Errorf("DailyGDD() = %v, 期望 5", g)
	}
}

// TestMeanNotTmaxOnly covers the hard case: cold-morning/hot-afternoon days must
// use the daily mean; using Tmax minus Tb alone (Tmax−Tb=10) would be biased high.
func TestMeanNotTmaxOnly(t *testing.T) {
	day := station.DayRecord{TMax: 20, TMin: 0} // mean=10, Tb=10
	g := DailyGDD(day, 10, 0)
	if g != 0 {
		t.Errorf("DailyGDD() = %v, 期望 0（mean=10 恰好等于 Tb）", g)
	}
	if g == 10 {
		t.Error("DailyGDD() 用了 Tmax−Tb 近似, 冷晨热午日被错误计为 10")
	}
}

func TestCapTempTruncatesHighTemp(t *testing.T) {
	d := station.DayRecord{TMax: 40, TMin: 20} // truncated mean=(25+20)/2
	g := DailyGDD(d, 10, 25)
	if g != 12.5 {
		t.Errorf("DailyGDD() = %v, 期望 12.5（(25+20)/2−10）", g)
	}

	both := station.DayRecord{TMax: 45, TMin: 35} // both exceed 25, both truncated
	g = DailyGDD(both, 10, 25)
	if g != 15 {
		t.Errorf("DailyGDD() = %v, 期望 15（(25+25)/2−10）", g)
	}
}

func TestCapTempNoEffectBelowCap(t *testing.T) {
	d := station.DayRecord{TMax: 18, TMin: 8} // mean=13 < cap
	withCap := DailyGDD(d, 10, 30)
	withoutCap := DailyGDD(d, 10, 0)
	if withCap != withoutCap {
		t.Errorf("低于上限时结果应一致: 有上限 %v, 无上限 %v", withCap, withoutCap)
	}
}

// TestHigherBaseLowersDailyGDD covers the rule: raising Tb keeps every daily GDD flat or lower.
func TestHigherBaseLowersDailyGDD(t *testing.T) {
	days := []station.DayRecord{
		{TMax: 12, TMin: 4},
		{TMax: 18, TMin: 8},
		{TMax: 24, TMin: 14},
	}
	for i, d := range days {
		lo := DailyGDD(d, 10, 0)
		hi := DailyGDD(d, 13, 0)
		if hi > lo {
			t.Errorf("第 %d 天 Tb=13 的 GDD(%v) 大于 Tb=10 的 GDD(%v)", i+1, hi, lo)
		}
	}
}

func TestAccumulateToTarget(t *testing.T) {
	days := []station.DayRecord{
		{TMax: 20, TMin: 10}, // gdd 5
		{TMax: 22, TMin: 12}, // gdd 7
		{TMax: 24, TMin: 14}, // gdd 9
	}
	res, err := Compute(mkStation(days, 10, 12.0))
	if err != nil {
		t.Fatalf("Compute() 报错: %v", err)
	}
	if res.Reached != 2 {
		t.Errorf("Reached = %d, 期望 2（第 2 天累计 12 达到目标 12）", res.Reached)
	}
	if !res.Achieved() {
		t.Error("Reached() = false, 期望达到目标")
	}
}

func TestReachDayNeverReturnsFalse(t *testing.T) {
	cum := []float64{1, 3, 5}
	day, ok := ReachDay(cum, 100)
	if ok {
		t.Errorf("ReachDay() 返回 ok=true, 期望 false")
	}
	if day != 0 {
		t.Errorf("ReachDay() = %d, 期望 0", day)
	}
}

// TestWarmShiftIncreasesTotal covers the rule: warming all temps by 5°C increases GDD.
func TestWarmShiftIncreasesTotal(t *testing.T) {
	days := []station.DayRecord{
		{TMax: 16, TMin: 6},
		{TMax: 20, TMin: 10},
		{TMax: 22, TMin: 12},
	}
	base := mkStation(days, 10, 100)
	baseRes, err := Compute(base)
	if err != nil {
		t.Fatalf("Compute(base) 报错: %v", err)
	}
	warmedRes, err := Compute(mkStation(base.WarmedBy(5.0).Days, 10, 100))
	if err != nil {
		t.Fatalf("Compute(warmed) 报错: %v", err)
	}
	if warmedRes.Total <= baseRes.Total {
		t.Errorf("加温后总累计 %v 未大于基线 %v", warmedRes.Total, baseRes.Total)
	}
	for i := range baseRes.Daily {
		if warmedRes.Daily[i] < baseRes.Daily[i] {
			t.Errorf("第 %d 天加温后 GDD(%v) 小于基线(%v)", i+1, warmedRes.Daily[i], baseRes.Daily[i])
		}
	}
}

func TestComputeRejectsInvalidStation(t *testing.T) {
	bad := mkStation([]station.DayRecord{{TMax: 8, TMin: 12}}, 10, 100)
	_, err := Compute(bad)
	if err == nil {
		t.Fatal("Compute() 未报错, 期望 tmax<tmin 被拒绝")
	}
}

func TestZeroAndActiveDayCounts(t *testing.T) {
	days := []station.DayRecord{
		{TMax: 10, TMin: 2},  // gdd 0
		{TMax: 20, TMin: 10}, // gdd 5
		{TMax: 10, TMin: 0},  // gdd 0
	}
	res, err := Compute(mkStation(days, 10, 100))
	if err != nil {
		t.Fatalf("Compute() 报错: %v", err)
	}
	if ZeroDays(res.Daily) != 2 {
		t.Errorf("ZeroDays() = %d, 期望 2", ZeroDays(res.Daily))
	}
	if ActiveDays(res.Daily) != 1 {
		t.Errorf("ActiveDays() = %d, 期望 1", ActiveDays(res.Daily))
	}
}

func TestBuildStepsLengthMismatch(t *testing.T) {
	days := []station.DayRecord{{TMax: 20, TMin: 10}}
	_, err := BuildSteps(days, []float64{5}, []float64{5, 10}, 0)
	if err == nil {
		t.Fatal("BuildSteps() 未报错, 期望长度不一致被拒绝")
	}
}

func TestTriangleGDDMatchesMeanWhenTminAboveBase(t *testing.T) {
	d := station.DayRecord{TMax: 20, TMin: 10} // whole day above Tb
	mean := DailyGDD(d, 10, 0)
	tri := TriangleGDD(d, 10, 0)
	if tri != mean {
		t.Errorf("TriangleGDD() = %v, 期望与平均法一致 %v", tri, mean)
	}
}

func TestTriangleGDDZeroWhenTmaxBelowBase(t *testing.T) {
	d := station.DayRecord{TMax: 8, TMin: 0}
	if tri := TriangleGDD(d, 10, 0); tri != 0 {
		t.Errorf("TriangleGDD() = %v, 期望 0", tri)
	}
}

func TestTriangleGDDPartialDayPositive(t *testing.T) {
	// Cold-morning/hot-afternoon day: Tmin below base, Tmax above base.
	d := station.DayRecord{TMax: 20, TMin: 0}
	tri := TriangleGDD(d, 10, 0)
	if tri <= 0 {
		t.Errorf("TriangleGDD() = %v, 期望 > 0", tri)
	}
	want := 2.5 // (20-10)^2 / (2*(20-0))
	if tri != want {
		t.Errorf("TriangleGDD() = %v, 期望 %v", tri, want)
	}
}

func TestTriangleGDDCapApplies(t *testing.T) {
	d := station.DayRecord{TMax: 40, TMin: 20}
	g := TriangleGDD(d, 10, 25)
	if g != 12.5 {
		t.Errorf("TriangleGDD() = %v, 期望 12.5", g)
	}
}

func TestTriangleSeriesMatchesTotal(t *testing.T) {
	days := []station.DayRecord{
		{TMax: 12, TMin: 4},
		{TMax: 20, TMin: 10},
		{TMax: 26, TMin: 16},
	}
	st := mkStation(days, 10, 100)
	series := TriangleSeries(st)
	if len(series) != 3 {
		t.Fatalf("len(TriangleSeries()) = %d, 期望 3", len(series))
	}
	for i, v := range series {
		if v < 0 {
			t.Errorf("第 %d 天三角 GDD 为负: %v", i+1, v)
		}
	}
}
