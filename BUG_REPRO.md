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

构建可以完成；故障出现在并行写入证据的 workflow 中。

## 故障触发步骤

```bash
go test -race -count=1 -run TestConcurrentEvidenceSubmissionKeepsAllReadings ./internal/api
```

该测试让 16 个 goroutine 同时对 `POST /calibrations/{id}/evidence` 提交读数。

## 实际错误输出

```text
--- FAIL: TestConcurrentEvidenceSubmissionKeepsAllReadings
    workflow_concurrency_test.go:49: expected 16 evidence records, got 6
    testing.go:1712: race detected during execution of test
FAIL
```

## 期望行为

所有并行 evidence 请求应完成，校准记录应保留 16 条读数，且 `-race` 不应报告数据竞争或出现并发 map 错误。
