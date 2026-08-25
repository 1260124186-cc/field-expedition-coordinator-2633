# field-expedition-coordinator__015 Docker 交付说明

基于 Go 实现的生态野外观察后端服务，一款后端服务，处理栖息地分区规则、野外远征安排、观察材料接收和策展复核。

## 项目概览
- Field Expedition Coordinator 是一个可本地运行的 Go 后端服务，用于安排生态野外观察远征、接收观察材料，并支持策展复核。
- Go module: `github.com/example/field-expedition-coordinator`

## 标准命令

```bash
go build ./...
go test ./...
```

## 实际启动入口

```bash
go run ./cmd/expedition
```

## Docker 构建

```bash
./build_benzhi_docker.sh field-expedition-coordinator__015-benzhi linux/amd64
docker run --rm -it field-expedition-coordinator__015-benzhi bash
```

## 环境

- 基础镜像: `golang:1.24.0`
- 依赖在镜像构建阶段预下载，容器内可直接执行 Go 构建和测试命令。
- 代码目录: `/app`
- 源码中检测到的服务端口: `8080`, `18085`
