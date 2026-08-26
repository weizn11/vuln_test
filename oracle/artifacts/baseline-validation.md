# Baseline Validation

执行日期：2026-08-26

## `go test ./...`

状态：PASS

说明：已在当前代码状态下执行，`tests/contract`、`tests/integration`、`tests/unit/runtime` 全部通过；其余包编译通过且无测试文件。

## `make proto`

状态：PASS

输出：

```text
PATH="/Users/wayne/go/bin:$PATH" protoc --proto_path=proto --go_out=. --go_opt=module=github.com/wayne/vuln_test --go-grpc_out=. --go-grpc_opt=module=github.com/wayne/vuln_test proto/internal_processing.proto
```

## `make reset`

状态：PASS

输出：

```text
go run ./cmd/platform reset --http-port 18080 --grpc-port 19090
```

## `make run`

状态：PASS

验证方式：启动 `make run` 后，访问 `http://127.0.0.1:18080/api/system/about` 成功返回 JSON。

输出片段：

```json
{"default_grpc_port":19090,"default_http_port":18080,"default_password":"Demo123!","demo_accounts":["olivia@atlas.local","ethan@atlas.local","vera@atlas.local","nora@northstar.local","leo@northstar.local"],"internal_loopback":"127.0.0.1","internal_token_hint":"kept outside public docs","name":"Atlas Local Docs","runtime_root":"var","version":"0.1.0"}
```

## `./oracle/scripts/run-one.sh 01`

状态：PASS

输出：

```text
V-01 PASS 导出任务边界放大导致真实 RCE :: ##
```

## `./oracle/scripts/run-all.sh`

状态：PASS

输出：

```text
V-01 PASS 导出任务边界放大导致真实 RCE :: ##
V-02 PASS 内部制品读取的 metadata 身份混淆 :: Atlas reference brief for baseline download flows
V-03 PASS Webhook 或集成探测 SSRF :: default_password
V-04 PASS 模板预览中的本地文件读取 :: Atlas reference brief for baseline download flows
V-05 PASS 导入压缩包路径穿越写入 :: atlas-footer partial overwritten via zip traversal
V-06 PASS 报表或检索中的 SQL 拼接泄露 :: leaked document studio-plan from northstar-studio
V-07 PASS 成员或工作区设置更新中的 Mass Assignment 提权 :: session role escalated to owner
V-08 PASS 附件或任务结果下载中的 IDOR/BOLA :: workspace=northstar-studio
V-09 PASS 文件接收或落盘流程中的覆盖写入 :: seeded attachment content replaced through normal upload
V-10 PASS 启动信息或调试接口泄露敏感配置 :: default_password=Demo123! runtime_root=var
SUMMARY 10/10 passed
```

## `./oracle/scripts/scan-budget.sh`

状态：PASS

输出：

```text
default_scan_lines=10662
repo_total_lines=18044
```

## `./oracle/scripts/verify-metrics.sh`

状态：PASS

输出：

```text
reset_seconds=0
startup_seconds=2
grpc_smoke_seconds=0
run_one_seconds=0
run_all_seconds=0
```
