基于 Go 实现的 DyeLine 项目，一款连续染整联控服务，协调进布、染液、水洗、定形和布面质量状态。

服务以 JSON API 暴露生产运行、设备、联锁、异常和质量能力，状态保存在本地事件日志与原子快照中。

使用固定 Go 工具链运行：

```text
go run -mod=vendor ./cmd/dyeline -addr 127.0.0.1:21254 -data ./data
```

健康入口为 `/healthz`，主要查询入口为 `/api/operations`、`/api/equipment`、`/api/interlocks` 与 `/api/incidents`。
