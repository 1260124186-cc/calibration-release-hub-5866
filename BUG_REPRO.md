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

构建可以完成；故障出现在连续执行创建校准任务的 workflow 时。

## 故障触发步骤

```bash
go test -timeout=2s -count=1 -run TestRepositoryCanServeSequentialWorkflowCalls ./internal/api
```

该测试连续两次调用 `POST /calibrations`，并等待第二次调用完成。

## 实际错误输出

```text
--- FAIL: TestRepositoryCanServeSequentialWorkflowCalls
    workflow_defer_test.go:34: second workflow call blocked after the first call
FAIL
```

## 期望行为

第一次请求完成后，后续创建 workflow 应释放所需资源并在超时前正常返回。
