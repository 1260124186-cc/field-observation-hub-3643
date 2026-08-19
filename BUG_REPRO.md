# 修复前故障复现（Docker）

## 项目与标准命令

项目使用 `go build ./...` 构建，定向复现命令为 `go test -count=1 -run TestThermistorRejectsObservationInsideSamplingInterval ./internal/service`。

## 环境构建与编译

在 linux/arm64 上执行 `docker build -f benzhi.Dockerfile -t go-field-observation-hub__006-bug:20260819 .` 成功，容器内 `go build ./...` 通过。

## 故障触发步骤

运行定向测试，先提交一条 thermistor 读数，再以五分钟间隔提交第二条读数。

## 实际错误输出

`expected interval rejection, got <nil>`

## 期望行为

相邻采样不足十五分钟的第二条读数应被拒绝。
