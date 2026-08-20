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

构建可以完成；故障出现在创建校准任务的错误响应路径。

## 故障触发步骤

```bash
go test -count=1 -run TestInvalidCalibrationIsReturnedAsClientError ./internal/api
```

该测试向 `POST /calibrations` 发送容差为 0 的非法请求。

## 实际错误输出

```text
--- FAIL: TestInvalidCalibrationIsReturnedAsClientError
    workflow_error_test.go:20: expected 400 for invalid tolerance, got 201: {"id":"calibration-101","request":"local-request","state":"collecting"}
FAIL
```

## 期望行为

非法容差必须作为客户端错误返回 HTTP 400，不能被 API 当作成功创建处理。
