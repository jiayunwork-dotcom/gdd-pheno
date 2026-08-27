package main

import (
	"fmt"
	"net/http"
	"os"

	"gdd-pheno/internal/gdd"
	"gdd-pheno/internal/schedule"
	"gdd-pheno/internal/server"
	"gdd-pheno/internal/station"
)

const version = "1.0.0"

const usageText = `gdd-pheno —— 作物物候积温核算

用法:
  gdd-pheno accum <算例.json>    打印逐日 GDD、累计积温与物候达标日
  gdd-pheno stage <算例.json>    预测各生长阶段积温达标日
  gdd-pheno check <算例.json>    交叉规则自查
  gdd-pheno version             打印版本
  gdd-pheno help                显示本帮助

算例示例:
  gdd-pheno accum example/maize-tb10.json

算例文件可写 "-" 从 stdin 读取：
  cat example/maize-tb10.json | gdd-pheno accum -

输入 JSON 字段（温度摄氏度，单位钉死）:
  顶层: name（可选）、unit（可选，只接受 celsius）、
        base_temp（基底温度 Tb，必填）、cap_temp（可选上限 Tc）、
        target_accum（目标积温，必填且 >0）、
        days（逐日记录，至少 1 天）、stages（可选生长阶段）
  每天: date（可选，YYYY-MM-DD）、tmax、tmin
  每阶段: name、target_accum（>0）

失败行为:
  tmax < tmin、空序列、target_accum ≤ 0、unit 不是 celsius、
  cap_temp 不大于 base_temp、日期乱序、JSON 非法、文件不存在——
  一律向 stderr 输出错误信息并以非零退出码结束。
`

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fail("缺少子命令，运行 gdd-pheno help 查看用法")
	}
	switch args[0] {
	case "accum":
		requireArg(args, 2, "accum 需要一个算例文件参数（或 - 表示 stdin）")
		runAccum(args[1])
	case "-http", "--http":
		runHTTP(args[1:])
	case "stage":
		requireArg(args, 2, "stage 需要一个算例文件参数（或 - 表示 stdin）")
		runStage(args[1])
	case "check":
		requireArg(args, 2, "check 需要一个算例文件参数（或 - 表示 stdin）")
		runCheck(args[1])
	case "version", "-v", "--version":
		fmt.Printf("gdd-pheno %s\n", version)
	case "help", "-h", "--help":
		fmt.Print(usageText)
	default:
		fail("未知子命令 %q，运行 gdd-pheno help 查看用法", args[0])
	}
}

func runHTTP(args []string) {
	addr := ":8080"
	if len(args) > 0 {
		addr = args[0]
	}
	if len(args) > 1 {
		fail("-http 至多一个监听地址")
	}
	fmt.Printf("gdd-pheno HTTP on http://localhost%s\n", addr)
	if err := http.ListenAndServe(addr, server.New("web", "example/maize-tb10.json")); err != nil {
		fail("HTTP: %v", err)
	}
}

func requireArg(args []string, n int, msg string) {
	if len(args) < n {
		fail("%s", msg)
	}
}

func runAccum(path string) {
	st, err := loadStation(path)
	if err != nil {
		fail("%v", err)
	}
	res, err := gdd.Compute(st)
	if err != nil {
		fail("%v", err)
	}
	season := schedule.NewSeason(res)
	fmt.Print(schedule.BuildReport(season).String())
}

func runStage(path string) {
	st, err := loadStation(path)
	if err != nil {
		fail("%v", err)
	}
	res, err := gdd.Compute(st)
	if err != nil {
		fail("%v", err)
	}
	rep, err := schedule.BuildForecastReport(res)
	if err != nil {
		fail("%v", err)
	}
	fmt.Print(rep.String())
}

func runCheck(path string) {
	st, err := loadStation(path)
	if err != nil {
		fail("%v", err)
	}
	rep, err := schedule.BuildCrossCheck(st)
	if err != nil {
		fail("%v", err)
	}
	fmt.Print(rep.String())
}

func loadStation(path string) (*station.Station, error) {
	if path == "-" {
		return station.ReadFrom(os.Stdin)
	}
	return station.LoadFile(path)
}

func fail(format string, a ...any) {
	fmt.Fprintf(os.Stderr, "gdd-pheno: "+format+"\n", a...)
	os.Exit(1)
}
