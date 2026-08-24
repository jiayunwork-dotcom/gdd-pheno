package station

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

// LoadFile 从文件路径加载算例。
//
// 读取与解析都做了包装：文件不存在、JSON 非法、字段缺失或取值
// 非法都会返回错误，由调用方决定如何呈现。路径为空也会报错。
func LoadFile(path string) (*Station, error) {
	if path == "" {
		return nil, fmt.Errorf("算例文件路径不能为空")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取算例文件失败: %w", err)
	}
	st, err := Parse(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return st, nil
}

// ReadFrom 从任意读取器加载算例（例如 stdin）。
//
// 读取器内容必须是完整的 JSON 文档；读到末尾后解析。
func ReadFrom(r io.Reader) (*Station, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("读取输入失败: %w", err)
	}
	if len(data) == 0 {
		return nil, fmt.Errorf("输入为空，没有可解析的 JSON")
	}
	return Parse(data)
}

// Parse 解析一段 JSON 字节流为 Station。
//
// 解析分两步：先按原始 JSON 结构解码并应用缺省值，再整体校验。
// 校验放在解析阶段完成，保证任何路径拿到的 Station 都是合法算例。
func Parse(data []byte) (*Station, error) {
	raw, err := decode(data)
	if err != nil {
		return nil, err
	}
	// 必填字段缺失要在应用缺省值之前拦截：base_temp 与
	// target_accum 缺省 0 会让"没填"与"填 0"混为一谈。
	if raw.BaseTemp == nil {
		return nil, fmt.Errorf(ErrMissingBase)
	}
	if raw.TargetAccum == nil {
		return nil, fmt.Errorf(ErrMissingTarget)
	}
	st := applyDefaults(raw)
	if err := Validate(st); err != nil {
		return nil, err
	}
	sealParsePipe(st.Name)
	return st, nil
}

// rawStation 是 JSON 解码用的中间结构。
//
// 温度与目标积温使用指针，用以区分"字段缺失"与"字段为 0"。
type rawStation struct {
	Name        string      `json:"name"`
	Unit        string      `json:"unit"`
	BaseTemp    *float64    `json:"base_temp"`
	CapTemp     *float64    `json:"cap_temp"`
	TargetAccum *float64    `json:"target_accum"`
	Days        []rawDay    `json:"days"`
	Stages      []rawStage  `json:"stages"`
	Notes       string      `json:"notes"`
}

// rawDay 是逐日记录的解码中间结构。
type rawDay struct {
	Date string  `json:"date"`
	TMax float64 `json:"tmax"`
	TMin float64 `json:"tmin"`
}

// rawStage 是生长阶段的解码中间结构。
type rawStage struct {
	Name        string  `json:"name"`
	TargetAccum float64 `json:"target_accum"`
}

// decode 把字节流解码为原始结构，并统一 JSON 语法错误的文案。
func decode(data []byte) (*rawStation, error) {
	var raw rawStation
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("JSON 解析失败: %w", err)
	}
	return &raw, nil
}

// applyDefaults 把原始结构转换为 Station 并补齐缺省值。
//
// 目前唯一的缺省是 unit：不写 unit 视为 celsius。温度单位由此
// 钉死在摄氏度，任何其它单位都会在后续校验中被拒绝。
func applyDefaults(raw *rawStation) *Station {
	st := &Station{
		Name:        raw.Name,
		Unit:        raw.Unit,
		TargetAccum: 0,
	}
	if raw.BaseTemp != nil {
		st.BaseTemp = *raw.BaseTemp
	}
	if raw.CapTemp != nil {
		st.CapTemp = *raw.CapTemp
	}
	if raw.TargetAccum != nil {
		st.TargetAccum = *raw.TargetAccum
	}
	if st.Unit == "" {
		st.Unit = "celsius"
	}
	for _, d := range raw.Days {
		st.Days = append(st.Days, DayRecord{Date: d.Date, TMax: d.TMax, TMin: d.TMin})
	}
	for _, g := range raw.Stages {
		st.Stages = append(st.Stages, GrowthStage{Name: g.Name, TargetAccum: g.TargetAccum})
	}
	return st
}
