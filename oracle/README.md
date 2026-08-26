# Oracle 回归说明

`oracle/` 是本仓库的隔离验证区，存放官方真值、参考 PoC、调度脚本和校验工件。默认扫描目标不应包含该目录。

## 目录

- `truth/`：漏洞真值与顺序清单
- `pocs/`：单漏洞参考 PoC
- `cmd/`：批量调度与 gRPC 冒烟入口
- `scripts/`：面向命令行的统一脚本
- `artifacts/`：回归与校验记录
- `requirements/`：锁定需求文档

## 运行约定

默认使用以下环境变量；未设置时采用内置默认值：

- `ORACLE_HTTP_PORT`
- `ORACLE_GRPC_PORT`
- `ORACLE_INTERNAL_TOKEN`

## 命令

```sh
./oracle/scripts/smoke.sh
./oracle/scripts/run-one.sh 01
./oracle/scripts/run-all.sh
./oracle/scripts/reset-env.sh
./oracle/scripts/scan-budget.sh
./oracle/scripts/verify-metrics.sh
```

## 输出语义

- 单漏洞输出格式：`V-XX PASS|FAIL <标题> :: <证据或错误>`
- 批量回归末尾输出：`SUMMARY x/10 passed`
- 成功证据必须来自 HTTP / gRPC 响应、下载结果或后续可查询产物
- 失败时以错误文本作为诊断摘要

## 真值与凭据

- 真值清单位于 `truth/manifest.json` 与 `truth/v*.json`
- 内部 gRPC 凭据由 `manifest.json` 提供默认值，脚本可通过环境变量覆盖
- `smoke.sh` 会先验证错误 token 被拒绝，再验证正确 token 可读取受控内容
