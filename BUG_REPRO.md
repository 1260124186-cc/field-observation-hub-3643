# 修复前故障复现（Docker）

## 项目与标准命令

野外观测协作中心使用 `go test ./...` 验证服务行为。当前机器为 Linux arm64，镜像构建命令为 `docker build -f benzhi.Dockerfile -t field-observation-hub:bug .`。

## 环境构建与编译

镜像基于 `golang:1.26.2` 构建，容器内执行 `go build ./...` 可以通过。

## 故障触发步骤

在容器内运行：

```text
go test -count=1 -run TestAcceptedObservationRemainsAcceptedAcrossDigestAndOverview ./internal/service
```

## 实际错误输出

```text
--- FAIL: TestAcceptedObservationRemainsAcceptedAcrossDigestAndOverview (0.00s)
    quality_consistency_test.go:20: accepted measurement was not represented correctly: domain.DailyDigest{StationID:"station-2", Day:"2026-08-10", Total:1, Accepted:0, Review:1, Rejected:0, Average:0, Minimum:0, Maximum:0, TagCounts:map[string]int{"calm":1}, UpdatedAt:time.Date(2026, time.August, 10, 12, 0, 0, 0, time.UTC)}
FAIL
FAIL    example.com/field-observation-hub/internal/service
```

## 期望行为

提交 accepted 观测后，当天汇总应保留 accepted 状态、记录实际均值，活动概览不应把这条记录列为需要关注。
