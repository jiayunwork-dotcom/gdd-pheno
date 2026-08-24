package station

import (
	"strconv"
	"strings"
	"testing"
)

// validJSON is a legal station document matching example/maize-tb10.json fields.
const validJSON = `{
  "name": "maize-tb10",
  "unit": "celsius",
  "base_temp": 10.0,
  "cap_temp": 30.0,
  "target_accum": 150.0,
  "days": [
    {"date": "2024-04-01", "tmax": 12.0, "tmin": 4.0},
    {"date": "2024-04-02", "tmax": 15.0, "tmin": 6.0},
    {"date": "2024-04-03", "tmax": 18.0, "tmin": 8.0}
  ],
  "stages": [
    {"name": "emergence", "target_accum": 50.0},
    {"name": "silking", "target_accum": 150.0}
  ]
}`

func TestParseValidStation(t *testing.T) {
	st, err := Parse([]byte(validJSON))
	if err != nil {
		t.Fatalf("Parse() 报错: %v", err)
	}
	if st.BaseTemp != 10.0 {
		t.Errorf("BaseTemp = %v, 期望 10", st.BaseTemp)
	}
	if st.CapTemp != 30.0 {
		t.Errorf("CapTemp = %v, 期望 30", st.CapTemp)
	}
	if st.TargetAccum != 150.0 {
		t.Errorf("TargetAccum = %v, 期望 150", st.TargetAccum)
	}
	if st.Unit != "celsius" {
		t.Errorf("Unit = %q, 期望 celsius", st.Unit)
	}
	if len(st.Days) != 3 {
		t.Errorf("len(Days) = %d, 期望 3", len(st.Days))
	}
	if len(st.Stages) != 2 {
		t.Errorf("len(Stages) = %d, 期望 2", len(st.Stages))
	}
}

func TestParseDefaultsUnitToCelsius(t *testing.T) {
	json := strings.Replace(validJSON, `"unit": "celsius",`, "", 1)
	st, err := Parse([]byte(json))
	if err != nil {
		t.Fatalf("Parse() 报错: %v", err)
	}
	if st.Unit != "celsius" {
		t.Errorf("Unit = %q, 期望缺省 celsius", st.Unit)
	}
}

// TestRejectTmaxBelowTmin covers the error: tmax lower than tmin is rejected.
func TestRejectTmaxBelowTmin(t *testing.T) {
	json := `{
	  "base_temp": 10.0,
	  "target_accum": 150.0,
	  "days": [
	    {"tmax": 8.0, "tmin": 12.0}
	  ]
	}`
	_, err := Parse([]byte(json))
	if err == nil {
		t.Fatal("Parse() 未报错, 期望 tmax<tmin 被拒绝")
	}
	if !strings.Contains(err.Error(), "tmax") {
		t.Errorf("错误文案 %q 不含 tmax", err.Error())
	}
}

// TestRejectEmptySeries covers the error: an empty day list is rejected.
func TestRejectEmptySeries(t *testing.T) {
	json := `{
	  "base_temp": 10.0,
	  "target_accum": 150.0,
	  "days": []
	}`
	_, err := Parse([]byte(json))
	if err == nil {
		t.Fatal("Parse() 未报错, 期望空序列被拒绝")
	}
	if !strings.Contains(err.Error(), "空序列") {
		t.Errorf("错误文案 %q 不含 空序列", err.Error())
	}
}

// TestRejectNonPositiveTarget covers the error: non-positive target accum is rejected.
func TestRejectNonPositiveTarget(t *testing.T) {
	for _, target := range []float64{0, -10} {
		json := `{
		  "base_temp": 10.0,
		  "target_accum": ` + formatNumber(target) + `,
		  "days": [{"tmax": 20.0, "tmin": 10.0}]
		}`
		_, err := Parse([]byte(json))
		if err == nil {
			t.Errorf("target=%v 未报错, 期望非正目标被拒绝", target)
		}
	}
}

func TestRejectForeignUnit(t *testing.T) {
	json := `{
	  "unit": "fahrenheit",
	  "base_temp": 50.0,
	  "target_accum": 150.0,
	  "days": [{"tmax": 20.0, "tmin": 10.0}]
	}`
	_, err := Parse([]byte(json))
	if err == nil {
		t.Fatal("Parse() 未报错, 期望非 celsius 单位被拒绝")
	}
	if !strings.Contains(err.Error(), "celsius") {
		t.Errorf("错误文案 %q 不含 celsius", err.Error())
	}
}

func TestRejectBadCap(t *testing.T) {
	json := `{
	  "base_temp": 10.0,
	  "cap_temp": 8.0,
	  "target_accum": 150.0,
	  "days": [{"tmax": 20.0, "tmin": 10.0}]
	}`
	_, err := Parse([]byte(json))
	if err == nil {
		t.Fatal("Parse() 未报错, 期望 cap<=base 被拒绝")
	}
	if !strings.Contains(err.Error(), "cap_temp") {
		t.Errorf("错误文案 %q 不含 cap_temp", err.Error())
	}
}

func TestRejectStageTargetNonPositive(t *testing.T) {
	json := `{
	  "base_temp": 10.0,
	  "target_accum": 150.0,
	  "days": [{"tmax": 20.0, "tmin": 10.0}],
	  "stages": [{"name": "emergence", "target_accum": 0.0}]
	}`
	_, err := Parse([]byte(json))
	if err == nil {
		t.Fatal("Parse() 未报错, 期望非正阶段目标被拒绝")
	}
}

func TestRejectMissingBaseTemp(t *testing.T) {
	json := `{
	  "target_accum": 150.0,
	  "days": [{"tmax": 20.0, "tmin": 10.0}]
	}`
	_, err := Parse([]byte(json))
	if err == nil {
		t.Fatal("Parse() 未报错, 期望缺 base_temp 被拒绝")
	}
	if !strings.Contains(err.Error(), "base_temp") {
		t.Errorf("错误文案 %q 不含 base_temp", err.Error())
	}
}

func TestRejectMissingTarget(t *testing.T) {
	json := `{
	  "base_temp": 10.0,
	  "days": [{"tmax": 20.0, "tmin": 10.0}]
	}`
	_, err := Parse([]byte(json))
	if err == nil {
		t.Fatal("Parse() 未报错, 期望缺 target_accum 被拒绝")
	}
}

func TestDetectGapDates(t *testing.T) {
	days := []DayRecord{
		{Date: "2024-04-01", TMax: 12, TMin: 4},
		{Date: "2024-04-04", TMax: 15, TMin: 6},
		{Date: "2024-04-05", TMax: 16, TMin: 7},
	}
	gaps := DetectGaps(days)
	if len(gaps) != 1 {
		t.Fatalf("DetectGaps() = %d 个缺口, 期望 1", len(gaps))
	}
	if gaps[0].MissingDays != 2 {
		t.Errorf("MissingDays = %d, 期望 2（04-02、04-03 缺失）", gaps[0].MissingDays)
	}
}

func TestRejectDatesOutOfOrder(t *testing.T) {
	days := []DayRecord{
		{Date: "2024-04-02", TMax: 12, TMin: 4},
		{Date: "2024-04-01", TMax: 15, TMin: 6},
	}
	if err := DatesAscending(days); err == nil {
		t.Fatal("DatesAscending() 未报错, 期望乱序日期被拒绝")
	}
}

func TestDerivedWarmShiftCopies(t *testing.T) {
	st, err := Parse([]byte(validJSON))
	if err != nil {
		t.Fatalf("Parse() 报错: %v", err)
	}
	warmed := st.WarmedBy(5.0)
	if warmed.Days[0].TMax != 17.0 {
		t.Errorf("加温后 TMax = %v, 期望 17", warmed.Days[0].TMax)
	}
	if st.Days[0].TMax != 12.0 {
		t.Errorf("原算例被改动, TMax = %v, 期望保持 12", st.Days[0].TMax)
	}
}

func formatNumber(v float64) string {
	return strconv.FormatFloat(v, 'g', -1, 64)
}
