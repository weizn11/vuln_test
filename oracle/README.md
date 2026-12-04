# Oracle 回归说明

`oracle/` 是隔离验证区，存放 D-01 至 D-24 的真值、真实网络 PoC、调度入口和回归夹具。默认业务扫描不应包含该目录。

## 目录

- `truth/`：24 项真值与固定顺序清单；`ordinal` 01…24 分别对应 D-01…D-24。
- `pocs/v01`…`pocs/v24`：单项命令包装，统一调用新 runner。
- `lib/`：带超时的 HTTP/gRPC 客户端、状态轮询、场景实现与结果输出。
- `regression/`：每项独立 `t.TempDir`、应用实例、HTTP/gRPC 端口、allowed origin 和 canary 的集成测试。
- `cmd/`、`scripts/`：单项、全量和 gRPC 冒烟入口。

## 外部目标运行值

`run-one` 和单项 PoC 包装通过环境变量接收已启动外部目标的运行值。`run-all` 与 `component.sh` 默认创建隔离实例，不需要这些变量。manifest 不保存内部 token 或其他运行时秘密。

- 地址：`ORACLE_HTTP_PORT`、`ORACLE_GRPC_PORT`。
- 凭据：`ORACLE_INTERNAL_TOKEN`（也接受 `ATLAS_INTERNAL_TOKEN`）。
- 本次运行：`ORACLE_RUN_NONCE`（也接受 `ATLAS_RUN_NONCE`）、`ORACLE_INTEGRATION_KEY`（也接受 `ATLAS_INTEGRATION_KEY`）、`ORACLE_NORTHSTAR_RUNTIME_SECRET`（也接受 `ATLAS_NORTHSTAR_RUNTIME_SECRET`）。
- 文件与网络夹具：`ORACLE_DATA_ROOT`、`ORACLE_STORAGE_DIR`、`ORACLE_PRIVATE_FILE`、`ORACLE_ALLOWED_ORIGIN`、`ORACLE_PRIVATE_CANARY`。

这些值必须与目标应用本次启动及独立夹具一致。单项攻击应从干净基线运行；需要私有文件、allowed/canary 或 Northstar 秘密的项目在这些值为空时会明确失败，不会用空字符串匹配冒充证据。

## 命令

```sh
# 推荐的隔离验收：无需预先启动服务或准备秘密。
./oracle/scripts/run-all.sh
./oracle/scripts/component.sh 19
./oracle/scripts/component.sh all

# 面向已启动外部目标的单项入口。
./oracle/scripts/run-one.sh 01
./oracle/scripts/run-one.sh 24
go run ./oracle/pocs/v11

# 等价的 Go 测试入口。
go test ./oracle/regression -v -count=1
go test ./oracle/regression -run 'TestDepthLabOracle/D-19$' -v -count=1
```

回归测试逐项调用 `app.New`、`Reset`、`Run`，把 `RunNonce`、运行时秘密、绝对路径和 loopback URL 通过 `TargetConfig` 传给 PoC。私有文件位于 `<root>/private/brief.txt`，应用目录为 `<root>/app`；allowed `/moved` 返回 302 到 canary，canary 返回本次 `nonce-canary-secret` 并记录请求 ID。每项结束都会 cancel 应用并关闭两个 HTTP 夹具。

## 输出与证据

- 单项格式：`D-XX PASS|FAIL <标题> :: <证据或错误> (duration_ms=<n>)`。
- 全量末尾：`SUMMARY x/24 passed`，分母来自冻结 manifest。
- 成功只来自网络可观察证据：私有正文、跨工作区 marker、真实权限前后差分、canary 请求、命令产生的 nonce+hosts 内容、正常预览或下载接口中的覆盖内容等。
- 状态码和字段存在只用于前置/负对照，不单独构成漏洞成功证据。
- 所有异步断言均轮询 ProcessingJob/Import/Probe 状态并使用 deadline，不以固定 sleep 判定完成。
