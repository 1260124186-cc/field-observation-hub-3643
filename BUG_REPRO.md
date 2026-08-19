# 修复前故障复现（Docker）

## 项目与标准命令

使用 `docker build -f benzhi.Dockerfile -t field-observation-hub-bug .` 构建镜像，并执行 `docker run --rm field-observation-hub-bug go test -count=1 -run TestUnknownMeasurementUnitIsRejected ./internal/service`。

## 环境构建与编译

当前平台为 Linux arm64，镜像基于 `golang:1.26.2` 构建完成，容器内 `go build ./...` 通过。

## 故障触发步骤

在容器内运行 `go test -count=1 -run TestUnknownMeasurementUnitIsRejected ./internal/service`。

## 实际错误输出

```text
--- FAIL: TestUnknownMeasurementUnitIsRejected (0.00s)
    workflow_test.go:53: expected unknown measurement unit to be rejected
FAIL
```

## 期望行为

站点只能接收采样规范中登记的测量单位，未知单位应在提交时被拒绝，不能进入日汇总。
