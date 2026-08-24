# gdd-pheno

gdd-pheno 是一个作物物候积温（Growing Degree Days）核算命令行工具。用户以 JSON 给出逐日最高/最低气温、基底温度 Tb 和目标积温，工具按平均法计算每日有效积温 `GDD = max(0, (Tmax+Tmin)/2 − Tb)`、累计积温，并给出累计达到目标积温的日期序号（物候点）。可选上限温度 Tc 会把超过它的高温截断后再计入。日平均温度低于基底温度的日子贡献为 0；序列结束仍未达到目标时如实报告缺口，绝不假报达标日。温度单位钉死在摄氏度。它是物候积温内核，不是农事日历，也不做腾发（ET0）或太阳位置计算。

## 用法

```text
go run . accum example/maize-tb10.json
```

`accum` 打印逐日核算（当天平均温度、GDD、累计积温）、物候结论与日期缺口警告。`example/maize-tb10.json` 是预置的春播玉米算例（Tb=10°C，4 月上旬冷日 GDD 应为 0）。其它子命令：

```text
gdd-pheno stage example/maize-tb10.json   预测各生长阶段积温达标日
gdd-pheno check example/maize-tb10.json   交叉规则自查（Tb 提高 / 整体加温 / 冷日）
gdd-pheno version / help
```

算例文件路径写 `-` 时从 stdin 读取：

```text
cat example/maize-tb10.json | gdd-pheno accum -
```

## 算例格式

`example/maize-tb10.json` 是预置算例，可直接运行：

```json
{
  "name": "maize-tb10",
  "unit": "celsius",
  "base_temp": 10.0,
  "cap_temp": 30.0,
  "target_accum": 150.0,
  "days": [
    { "date": "2024-04-01", "tmax": 12.0, "tmin": 4.0 }
  ],
  "stages": [
    { "name": "emergence", "target_accum": 50.0 }
  ]
}
```

- `base_temp` 是基底温度 Tb（摄氏度，必填）。
- `cap_temp` 是可选上限 Tc；超过 Tc 的高温按 Tc 计入；不填则不截断。
- `target_accum` 是目标积温（摄氏度·日，必填且必须大于 0）。
- `days` 至少 1 天；每天 `tmax`、`tmin` 必填，`date`（YYYY-MM-DD）可选，提供日期时可做缺口检测。
- `stages` 是可选生长阶段列表（阶段名 + 目标积温），供 `stage` 子命令预测达标日。
- `unit` 只接受 `celsius`（缺省同值）；温度单位钉死在摄氏度，不提供其它单位换算。

## 关键约定

- 每日 GDD 用平均法 `(Tmax+Tmin)/2 − Tb`，低于 Tb 的日子贡献 0；不采用 `Tmax − Tb` 之类的近似。
- 累计积温达到目标才报告物候点；未达到则报告与目标的差值。
- 提供日期且日期不连续时，报表如实标出缺口区间，缺口内天数不计入累计。
- 交叉规则（`check` 子命令可自查）：只把 Tb 提高 ⇒ 每日 GDD 不增、累计下降、达标更晚；只把全部气温加 5°C（仍低于 Tc）⇒ GDD 增加；冷于 Tb 的日子加温但不到 Tb ⇒ 累计不变。

## 失败行为

最高气温低于最低气温、空序列、目标积温非正、unit 不是 celsius、cap_temp 不大于 base_temp、日期乱序、JSON 非法、文件不存在，一律向 stderr 输出错误信息并以非零退出码结束，绝不静默给出数值。

## 构建与测试

```text
go build ./...
go test ./...
go run . accum example/maize-tb10.json
```

## 目录

- `internal/station/` — 算例模型、JSON 加载与逐项校验（含缺口检测）
- `internal/gdd/` — GDD 公式、累计积温、达标日与交叉规则自查
- `internal/schedule/` — 生长阶段达标预测、报表与自查文本渲染
- `example/` — 离线小算例
