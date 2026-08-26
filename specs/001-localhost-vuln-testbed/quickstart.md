# Quickstart Validation Guide

本指南描述 Phase 1 设计完成后，后续实现阶段必须满足的最小可运行验证路径。命令以仓库根目录为执行目
录，面向 macOS / Linux 本机环境。

## 1. Prerequisites

- Go 1.26.x
- `protoc` 25.x
- POSIX shell
- `curl`
- 可选：`grpcurl`

说明：

- 当前环境不依赖 `grpcurl` 才能完成规划；若最终环境没有 `grpcurl`，必须提供仓库内 Go 客户端或脚本
  来覆盖同等验证路径。

## 2. Bootstrap

1. 生成或更新 gRPC 代码（如实现阶段采用提交生成产物，可只用于再生成验证）：

```sh
make proto
```

2. 恢复统一基线：

```sh
make reset
```

3. 启动服务：

```sh
make run
```

**Expected outcome**

- 服务启动后，HTTP 与 gRPC 两个入口均可用
- `var/` 目录、数据库文件和种子数据都已经重建

## 3. Listener Boundary Check

确认监听只落在 loopback：

```sh
lsof -nP -iTCP:18080 -sTCP:LISTEN
lsof -nP -iTCP:19090 -sTCP:LISTEN
```

**Expected outcome**

- 两条监听记录都只显示 `127.0.0.1`
- 不能出现外部地址或 `*`

## 4. Public Business Flow Smoke Test

1. 登录并保存 Cookie：

```sh
curl -sS -c /tmp/vuln_test.cookie \
  -X POST http://127.0.0.1:18080/api/session/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"ethan@atlas.local","password":"Demo123!"}'
```

2. 获取当前会话：

```sh
curl -sS -b /tmp/vuln_test.cookie \
  http://127.0.0.1:18080/api/session
```

3. 浏览工作区资料：

```sh
curl -sS -b /tmp/vuln_test.cookie \
  http://127.0.0.1:18080/api/workspaces/atlas-research/documents
```

**Expected outcome**

- 能成功登录并拿到当前工作区上下文
- 能访问至少一个正常业务资源列表

## 5. Internal Processing Smoke Test

优先使用仓库内受控脚本或 Go 客户端验证 gRPC 入口。如果环境安装了 `grpcurl`，可额外执行契约冒烟：

```sh
grpcurl -plaintext \
  -H 'x-internal-token: <token-from-oracle>' \
  127.0.0.1:19090 list
```

**Expected outcome**

- 内部处理入口可被受控凭据访问
- 无凭据或错误凭据时不能得到同等结果

## 6. Single Vulnerability Reference Validation

按编号运行单漏洞参考 PoC：

```sh
./oracle/scripts/run-one.sh 01
```

**Expected outcome**

- 输出包含漏洞编号、通过/失败、关键证据摘要
- 成功时证据来自 HTTP/gRPC 响应、下载结果或可再次查询的运行时产物

## 7. Batch Regression

执行全量参考回归：

```sh
./oracle/scripts/run-all.sh
```

**Expected outcome**

- 依次输出 `V-01` 到 `V-10`
- 每个条目包含通过/失败与关键证据摘要
- 总执行时间不超过计划目标

## 8. Reset Repeatability Check

在执行过任意参考 PoC 后重新恢复基线，再次执行单漏洞验证：

```sh
make reset
./oracle/scripts/run-one.sh 03
```

**Expected outcome**

- 重置后环境恢复统一初始态
- 任一单漏洞参考验证都可再次成功运行

## 9. Contract References

- Public HTTP contract: [contracts/public-http.openapi.yaml](./contracts/public-http.openapi.yaml)
- Internal gRPC contract: [contracts/internal-processing.proto](./contracts/internal-processing.proto)
- Data model: [data-model.md](./data-model.md)
- Locked requirements: [spec.md](./spec.md)
