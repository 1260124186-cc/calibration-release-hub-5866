# 项目与标准命令

项目：calibration-release-hub
标准复现命令：

```bash
go test -count=1 -run TestReleaseWithoutReviewerIsRejectedBeforePublishing ./internal/api
```

# 环境构建与编译

在 macOS arm64 主机上，进入项目目录后执行：

```bash
go build ./...
```

命令可完成编译。

# 故障触发步骤

1. 创建一个包含两条有效测量证据的校准任务。
2. 向该任务的发布接口提交空的 `reviewer` 字段。
3. 观察发布响应和随后查询任务状态。

# 实际错误输出

```text
--- FAIL: TestReleaseWithoutReviewerIsRejectedBeforePublishing (0.00s)
    release_validation_test.go:36: release without reviewer was accepted: {"decision_state":"reviewing","id":"calibration-101","released":true,"reviewer":"","state":"released"}
FAIL
FAIL    calibration-release-hub/internal/api    ...
```

# 期望行为

缺少审核人的发布请求应被拒绝，校准任务不应被标记为 `released`，也不应把无效发布决策写入仓储；正常提供审核人的发布流程应继续工作。
