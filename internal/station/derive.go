package station

import "fmt"

// Derived 是一个派生算例：在原算例基础上改动某一参数得到的副本。
//
// 派生算例用于交叉规则自查：保持序列不变、只动一个变量，观察
// 每日 GDD、累计积温与达标日如何变化，从而验证内核自洽。
type Derived struct {
	// Label 描述派生方式，例如 "Tb+3°C"。
	Label string
	// Station 是派生后的算例。
	Station *Station
}

// Clone 深拷贝算例，保证派生副本与原算例互不影响。
func (s *Station) Clone() *Station {
	c := *s
	c.Days = make([]DayRecord, len(s.Days))
	copy(c.Days, s.Days)
	c.Stages = make([]GrowthStage, len(s.Stages))
	copy(c.Stages, s.Stages)
	return &c
}

// WithBaseTemp 返回基底温度改为 tb 的副本。
func (s *Station) WithBaseTemp(tb float64) *Station {
	c := s.Clone()
	c.BaseTemp = tb
	return c
}

// WithCapTemp 返回上限温度改为 tc 的副本。
func (s *Station) WithCapTemp(tc float64) *Station {
	c := s.Clone()
	c.CapTemp = tc
	return c
}

// WarmedBy 返回所有日最高/最低气温加 delta 度的副本。
//
// 交叉规则要求加温后的温度仍低于 Tc，调用方自行保证；本方法只
// 负责构造副本，不校验派生结果。
func (s *Station) WarmedBy(delta float64) *Station {
	c := s.Clone()
	for i := range c.Days {
		c.Days[i].TMax += delta
		c.Days[i].TMin += delta
	}
	return c
}

// CooledBy 返回所有日最高/最低气温减 delta 度的副本（WarmedBy 的逆）。
func (s *Station) CooledBy(delta float64) *Station {
	return s.WarmedBy(-delta)
}

// BaseShift 生成把 Tb 提高 delta 的派生算例。
func (s *Station) BaseShift(delta float64) Derived {
	return Derived{
		Label:   "基底温度 Tb 提高 " + trimFloat(delta) + "°C",
		Station: s.WithBaseTemp(s.BaseTemp + delta),
	}
}

// WarmShift 生成把所有气温加 delta 度的派生算例。
func (s *Station) WarmShift(delta float64) Derived {
	return Derived{
		Label:   "全部气温 +" + trimFloat(delta) + "°C",
		Station: s.WarmedBy(delta),
	}
}

// trimFloat 以最短可读形式打印浮点数（%g），用于派生标签。
func trimFloat(v float64) string {
	return fmt.Sprintf("%g", v)
}
