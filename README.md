# Field Expedition Coordinator

Field Expedition Coordinator 是一个可本地运行的 Go 后端服务，用于安排生态野外观察远征、接收观察材料，并支持策展复核。

## 运行

```bash
EXPEDITION_ADDR=:18085 go run ./cmd/expedition
```

服务提供 `GET /healthz`、`POST /v1/expeditions`、`POST /v1/observations` 与 `POST /v1/reviews`。项目仅使用内存数据，便于演示完整的远征安排、材料接收和复核流程。

## 测试

```bash
go test ./...
```
