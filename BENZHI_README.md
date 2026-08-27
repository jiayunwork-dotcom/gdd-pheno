# gdd-pheno：Go 作物物候积温 Web 服务（平均法 GDD + 正弦日进程 + 前端控制台）

给定逐日最高/最低气温、基底温度与目标积温，核算每日与累计 GDD 及达标日；提供 `/api/accum` 与嵌入网页。

## 构建 / 运行 / 测试

```text
go build ./...
./gdd-pheno -http :8080
curl -s http://127.0.0.1:8080/api/example
go run . accum example/maize-tb10.json
go test ./...
```

## 评测镜像

- `benzhi.Dockerfile`
- `build_benzhi_docker.sh`
- `BENZHI_README.md`（本文件）

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh <image-name> linux/amd64
docker run -d -P --name gdd-pheno-b14 <image-name>:latest
curl -s http://127.0.0.1:$(docker port gdd-pheno-b14 8080 | cut -d: -f2)/api/example
docker rm -f gdd-pheno-b14
```
