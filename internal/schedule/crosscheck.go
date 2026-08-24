package schedule

import (
	"fmt"
	"strings"

	"gdd-pheno/internal/gdd"
	"gdd-pheno/internal/station"
)

// CrossCheckReport 是交叉规则自查的完整文本呈现。
type CrossCheckReport struct {
	// Title 是标题行。
	Title string
	// Summary 是基线核算一行摘要。
	Summary string
	// Checks 是逐条规则结果文本。
	Checks []string
	// Comparison 是派生场景逐日对照文本（可选）。
	Comparison string
}

// BuildCrossCheck 运行交叉规则自查并渲染为报告。
func BuildCrossCheck(st *station.Station) (*CrossCheckReport, error) {
	checks, err := gdd.RunCrossChecks(st)
	if err != nil {
		return nil, err
	}
	res, err := gdd.Compute(st)
	if err != nil {
		return nil, err
	}
	lines := make([]string, 0, len(checks))
	for _, c := range checks {
		mark := "PASS"
		if !c.Pass {
			mark = "FAIL"
		}
		lines = append(lines, fmt.Sprintf("[%s] %s: %s", mark, c.Name, c.Detail))
	}
	return &CrossCheckReport{
		Title:   st.Describe(),
		Summary: OneLine(res),
		Checks:  lines,
	}, nil
}

// String 渲染自查报告。
func (r *CrossCheckReport) String() string {
	var b strings.Builder
	b.WriteString(r.Title)
	b.WriteString("\n")
	b.WriteString(r.Summary)
	b.WriteString("\n")
	for _, line := range r.Checks {
		b.WriteString(line)
		b.WriteString("\n")
	}
	return b.String()
}

// ComparisonText 渲染派生场景的逐日对照（用于 accum 的自查段）。
//
// 把基线、派生与每日差值并排打印；数值全部来自内核核算。
func ComparisonText(base *gdd.Result, derived []gdd.DerivedResult) string {
	var b strings.Builder
	for _, d := range derived {
		fmt.Fprintf(&b, "%s\n", d.Label)
		fmt.Fprintf(&b, "  总累计 %g → %g（Δ%+g°C·d）；达标日 %d → %d\n",
			base.Total, d.Result.Total, d.TotalDelta,
			base.Reached, d.Result.Reached)
		marks := []string{"每日GDD不增", "每日GDD不减"}
		var kept []string
		if d.EveryDayLE {
			kept = append(kept, marks[0])
		}
		if d.EveryDayGE {
			kept = append(kept, marks[1])
		}
		if len(kept) > 0 {
			fmt.Fprintf(&b, "  逐日关系：%s\n", strings.Join(kept, "、"))
		}
	}
	return b.String()
}
