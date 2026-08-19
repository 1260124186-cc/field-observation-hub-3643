# 野外观测协作中心

野外观测协作中心是一个本地 Go HTTP 服务，供研究团队协调生态观测活动、登记监测站点、提交现场测量并查看按日汇总。它使用内存数据存储，适合研究流程演示与接口集成测试。

## 使用角色与流程

- 研究协调员建立带时间窗口的观测活动。
- 现场观察员为活动登记监测站点并提交带质量标记的观测。
- 数据审核员查看站点日汇总和活动概览，关注需要复查的观测。

## 目录结构

- `cmd/field-observation-hub`：HTTP 服务入口。
- `internal/domain`：活动、站点、观测和汇总的业务规则。
- `internal/store`：并发安全的内存存储。
- `internal/digest`：日汇总、质量和标签统计。
- `internal/service`：跨实体业务编排。
- `internal/httpapi`：JSON HTTP 路由与请求处理。

## 运行

```bash
go run ./cmd/field-observation-hub
```

服务默认监听 `:8094`。可用 `FIELD_HUB_ADDR` 指定其他监听地址。

```bash
curl http://localhost:8094/healthz
go build ./...
go test ./...
```

## API 入口

- `POST /api/campaigns` 建立观测活动。
- `POST /api/campaigns/{id}/stations` 登记监测站点。
- `POST /api/stations/{id}/observations` 提交现场观测。
- `GET /api/stations/{id}/digest?day=YYYY-MM-DD` 查询日汇总。
- `GET /api/campaigns/{id}/overview` 查询活动概览。

请求体均使用 JSON；时间字段使用 RFC3339。服务不需要数据库或其他环境变量。
