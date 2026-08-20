# 修复前故障复现（Docker）

## 项目与标准命令

本项目是实验室设备校准证据与结论发布服务，使用 Go 工具链运行。标准构建与测试命令为：

```text
go build ./...
go test ./...
```

## 环境构建与编译

在当前机器的 Docker arm64 平台上，使用生成的多架构镜像配置构建 bug 环境，镜像构建和 `go build ./...` 均通过。

## 故障触发步骤

执行真实 HTTP workflow 对应的定向回归命令：

```text
go test -count=1 -run TestDuplicateCalibrationIsReportedAsConflict ./internal/api
```

该命令覆盖 `POST /calibrations` 的故障场景。

## 实际错误输出

```text
--- FAIL: TestDuplicateCalibrationIsReportedAsConflict (0.00s)
    workflow_error_propagation_test.go:26: duplicate create should be conflict, got 400: {"error":"calibration already exists","code":"invalid_request","retry":false}
FAIL
FAIL	calibration-release-hub/internal/api	0.764s
```

## 期望行为

重复任务创建应返回 409，并在响应中保留 already_exists 的冲突语义。
