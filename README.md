# sagabook

本地补偿事务编排服务。把多步事务的每一步正向动作与对应补偿登记进账本，
失败时按逆序回滚，状态落 SQLite 与预写日志，进程被杀死后重启可恢复。

时钟 Asia/Shanghai。`docker compose up --build -d` 后访问 http://127.0.0.1:18104/ 。

## 构建 / 运行 / 测试

```bash
go build ./...
go test ./...
go vet ./...
```

## HTTP 接口

- `GET  /health` — 健康
- `GET  /` — 运维页（embed.FS）
- `POST /v1/sagas` — 登记一个 saga，返回 id
- `GET  /v1/sagas` — 列出摘要（`?recent=N` 取最近）
- `GET  /v1/sagas/{id}` — 详情（每步状态与产物）
- `POST /v1/sagas/{id}/advance` — 推进下一步正向动作
- `POST /v1/sagas/{id}/compensate` — 按逆序补偿
- `GET  /v1/stats` · `GET /v1/events` · `GET /v1/history`

## 端口

写死宿主端口 `18104`。
