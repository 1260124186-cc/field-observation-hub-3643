# 修复前故障复现（Docker）

## 项目与标准命令

项目为 field-observation-hub。使用 `docker build -f benzhi.Dockerfile -t field-observation-hub-bug .` 构建镜像，并以 `docker run --rm field-observation-hub-bug go test -count=1 -run TestReviewObservationDoesNotAlterFieldAnalysis ./internal/service` 触发故障。

## 环境构建与编译

当前平台为 darwin/arm64。镜像构建完成后，容器内执行 `go build ./...` 通过。

## 故障触发步骤

在容器内运行 `go test -count=1 -run TestReviewObservationDoesNotAlterFieldAnalysis ./internal/service`。

## 实际错误输出

```text
--- FAIL: TestReviewObservationDoesNotAlterFieldAnalysis (0.00s)
    workflow_test.go:77: accepted analysis included 4 points, want 3
FAIL
FAIL\texample.com/field-observation-hub/internal/service
```

## 期望行为

待复查的水温记录保留给复核流程，但不应计入正式趋势、异常分析或每日覆盖率。
