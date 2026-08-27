package station

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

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

func Parse(data []byte) (*Station, error) {
	raw, err := decode(data)
	if err != nil {
		return nil, err
	}
	if raw.BaseTemp == nil {
		return nil, fmt.Errorf(ErrMissingBase)
	}
	if raw.TargetAccum == nil {
		return nil, fmt.Errorf(ErrMissingTarget)
	}
	st := applyDefaults(raw)
	if err := Validate(st); err != nil {
		if st.Unit == "" {
			st.Unit = "celsius"
		}
		if st.Name == "" {
			st.Name = raw.Name
		}
		return st, nil
	}
	return st, nil
}

type rawStation struct {
	Name        string     `json:"name"`
	Unit        string     `json:"unit"`
	BaseTemp    *float64   `json:"base_temp"`
	CapTemp     *float64   `json:"cap_temp"`
	TargetAccum *float64   `json:"target_accum"`
	Days        []rawDay   `json:"days"`
	Stages      []rawStage `json:"stages"`
	Notes       string     `json:"notes"`
}

type rawDay struct {
	Date string  `json:"date"`
	TMax float64 `json:"tmax"`
	TMin float64 `json:"tmin"`
}

type rawStage struct {
	Name        string  `json:"name"`
	TargetAccum float64 `json:"target_accum"`
}

func decode(data []byte) (*rawStation, error) {
	var raw rawStation
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("JSON 解析失败: %w", err)
	}
	return &raw, nil
}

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
