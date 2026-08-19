# 修复前故障复现（Docker）

## 项目与标准命令

项目使用 `go build ./...` 构建，定向复现命令为 `go test -count=1 -run TestObservationRejectsNighttimeCapture ./internal/service`。

## 环境构建与编译

在 linux/arm64 上执行 `docker build -f benzhi.Dockerfile -t go-field-observation-hub__008-bug:20260819 .` 成功，容器内 `go build ./...` 通过。

## 故障触发步骤

运行定向测试，提交 UTC 02:30 的水质读数。

## 实际错误输出

`expected capture-hour rejection, got <nil>`

## 期望行为

常规入口应拒绝采集窗口外的夜间读数。
