# Calibration Release Hub

Calibration Release Hub 是供实验室工程师和质量协调员使用的设备校准结论服务。工程师创建一轮校准任务，提交多次测量证据；质量协调员在证据齐全且偏差满足规则时发布结论。

## 目录

- `cmd/server`：HTTP 服务入口。
- `internal/api`：路由、请求解码和响应编码。
- `internal/service`：校准任务、证据和发布工作流。
- `internal/domain`：业务对象、状态、规则和事件。
- `internal/store`：进程内快照存储。

## 运行

```bash
go run ./cmd/server
go test ./...
```

服务默认监听 `127.0.0.1:18093`。可通过 `CALIBRATION_ADDR` 修改监听地址。

可用接口：`GET /healthz`、`POST /calibrations`、`POST /calibrations/{id}/evidence`、`POST /calibrations/{id}/release`。
