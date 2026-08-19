# 修复前故障复现（Docker）

## 项目与标准命令

使用 `docker build -f benzhi.Dockerfile -t field-observation-hub-bug .` 构建镜像，并执行 `docker run --rm field-observation-hub-bug go test -count=1 -run TestDisabledStationDoesNotInflateCurrentOverview ./internal/service`。

## 环境构建与编译

当前平台为 Linux arm64，镜像基于 `golang:1.26.2` 构建完成，容器内 `go build ./...` 通过。

## 故障触发步骤

在容器内运行 `go test -count=1 -run TestDisabledStationDoesNotInflateCurrentOverview ./internal/service`。

## 实际错误输出

```text
--- FAIL: TestDisabledStationDoesNotInflateCurrentOverview (0.00s)
    workflow_test.go:69: disabled station still inflates current overview: domain.CampaignOverview{... StationCount:2, ObservationCount:2, QualityCounts:map[string]int{"accepted":2, "rejected":0, "review":0}, ...}
FAIL
```

## 期望行为

活动概览只统计启用站点及其观测，暂停站点的历史读数不应继续影响当前站点数量、观测数量和质量统计。
