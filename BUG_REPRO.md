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
go test -count=1 -run TestReleasedCalibrationKeepsDecisionInSubsequentReads ./internal/api
```

该命令覆盖 `GET /calibrations/{id}` 的故障场景。

## 实际错误输出

```text
--- FAIL: TestReleasedCalibrationKeepsDecisionInSubsequentReads (0.00s)
    workflow_state_test.go:35: release metadata disappeared from read response: {"average":10,"can_release":true,"deviation":0,"device":"state-copy-device","evidence":2,"id":"state-copy","policy":"laboratory-calibration","released_by":"","state":"released"}
FAIL
FAIL	calibration-release-hub/internal/api	0.007s
```

## 期望行为

发布成功后再次查询应保留 released_by 等决策信息。
