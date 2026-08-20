# 故障复现

## 项目与标准命令

本项目是本地实验设备校准证据与结论发布服务，使用 Go 工具链运行。

```bash
go build ./...
go test ./...
```

## 环境构建与编译

```bash
go build ./...
```

构建可以完成；故障出现在已取消请求的 evidence workflow。

## 故障触发步骤

```bash
go test -count=1 -run TestCanceledEvidenceRequestDoesNotCommitState ./internal/api
```

该测试取消请求上下文后，调用 `POST /calibrations/{id}/evidence`。

## 实际错误输出

```text
--- FAIL: TestCanceledEvidenceRequestDoesNotCommitState
    workflow_context_test.go:31: canceled request committed 1 evidence records
FAIL
```

## 期望行为

已取消的请求不应提交新的 evidence，也不应改变校准状态。
