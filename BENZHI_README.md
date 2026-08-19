# field-observation-hub__008 Docker 交付说明

## 项目概览
- 野外观测协作中心是一个本地 Go HTTP 服务，供研究团队协调生态观测活动、登记监测站点、提交现场测量并查看按日汇总。它使用内存数据存储，适合研究流程演示与接口集成测试。
- Go module: `example.com/field-observation-hub`

## 标准命令

```bash
go build ./...
go test ./...
```

## 实际启动入口

```bash
go run ./cmd/field-observation-hub
```

## Docker 构建

```bash
./build_benzhi_docker.sh field-observation-hub__008-benzhi linux/amd64
docker run --rm -it field-observation-hub__008-benzhi bash
```

## 环境

- 基础镜像: `golang:1.26.2`
- 依赖在镜像构建阶段预下载，容器内可直接执行 Go 构建和测试命令。
- 代码目录: `/app`
- 源码中检测到的服务端口: `12`, `59`, `8094`
