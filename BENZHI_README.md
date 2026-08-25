# cp-atten：Go 埋地管道阴极保护电流衰减核算命令行与 HTTP API 服务

cp-atten 读入管道纵向电阻 r、涂层漏电电导 g、注入点电流与保护电位准则（JSON），按电阻–电导传输线方程 d²E/dx²=r·g·E 求双曲解，输出电位/电流沿管长的分布、衰减常数 α=√(r·g)、特征阻抗 Zc=√(r/g) 与保护长度，并标记注入点过保护风险。

## 构建 / 运行 / 测试

```text
go build ./...
go run . profile example/coated-km.json
go test ./...
```

其他子命令见项目 `README.md`：`summary`、`table`、`check`、`compare`、`version`、`help`。算例文件可写 `-` 从 stdin 读取。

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
