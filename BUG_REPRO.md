# 修复前故障复现（Docker）

## 项目与标准命令

使用 `docker build -f benzhi.Dockerfile -t field-observation-hub-bug .` 构建镜像，并执行 `docker run --rm field-observation-hub-bug go test -count=1 -run TestThermistorRejectsIncompatibleProtocolReading ./internal/service`。

## 环境构建与编译

当前平台为 darwin/arm64，镜像构建完成后容器内 `go build ./...` 通过。

## 故障触发步骤

运行 `go test -count=1 -run TestThermistorRejectsIncompatibleProtocolReading ./internal/service`。

## 实际错误输出

```text
--- FAIL: TestThermistorRejectsIncompatibleProtocolReading (0.00s)
    workflow_test.go:53: expected incompatible pH reading to be rejected for a thermistor
FAIL
```

## 期望行为

thermistor 站点只能接收其采样协议允许的温度观测，pH 读数应在提交时被拒绝。
