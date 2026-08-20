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

构建可以完成；故障出现在 evidence 状态保存后的读取结果。

## 故障触发步骤

```bash
go test -count=1 -run TestEvidenceCountDoesNotDuplicateAcrossReads ./internal/api
```

该测试通过 `POST /calibrations/{id}/evidence` 只提交一次读数，然后读取校准状态。

## 实际错误输出

```text
--- FAIL: TestEvidenceCountDoesNotDuplicateAcrossReads
    workflow_slice_test.go:32: expected one reading after one submission, got 4
FAIL
```

## 期望行为

一次 evidence 提交后，公开返回和后续读取中的 evidence 数量都应为 1，不能重复保留读数。
