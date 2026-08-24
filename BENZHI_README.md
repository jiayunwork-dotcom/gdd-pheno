# gdd-pheno：作物物候积温核算命令行工具

gdd-pheno 读入逐日最高/最低气温、基底温度 Tb 与目标积温（JSON），按平均法核算每日有效积温 `GDD=max(0,(Tmax+Tmin)/2−Tb)`、累计积温与达到目标的日期序号，并可预测生长阶段达标日。

## 构建 / 运行 / 测试

```text
go build ./...
go run . accum example/maize-tb10.json
go test ./...
```

其它子命令 `stage`、`check`、`version`、`help` 与算例格式见项目 `README.md`。算例文件可写 `-` 从 stdin 读取。

## 评测镜像

本目录评测专用文件（勿覆盖项目自带 Dockerfile/README）：

- `benzhi.Dockerfile`
- `build_benzhi_docker.sh`
- `BENZHI_README.md`（本文件）

两种架构都要构建并进容器验证：

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh <image-name> linux/arm64
./build_benzhi_docker.sh <image-name> linux/amd64
docker run -it <image-name>:latest
```
