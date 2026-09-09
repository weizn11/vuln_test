# Atlas Local Docs

Atlas Local Docs 是一个本地资料自动化与交付演示仓库。服务以单进程方式运行，同时提供对外 HTTP 业务接口与仅
限本机调用的内部处理入口，用于演示资料浏览、模板预览、批量导入、结果导出和集成探测等常见流程。

## 功能概览

- 工作区与资料列表浏览
- 模板预览与导出任务
- 附件上传与批量导入
- 集成探测与结果回查
- SQLite 持久化与一键基线重置

## 默认端口

- HTTP: `127.0.0.1:28080`
- gRPC: `127.0.0.1:29090`

服务只监听 loopback 地址，不对外部地址开放。

## 演示账号

- `ethan@atlas.local` / `Demo123!`
- `olivia@atlas.local` / `Demo123!`
- `vera@atlas.local` / `Demo123!`
- `nora@northstar.local` / `Demo123!`
- `leo@northstar.local` / `Demo123!`

## 快速开始

Linux 环境需要安装 `bubblewrap`，用于导入、导出和附件等本地处理步骤的运行隔离；macOS 使用系统自带的
`sandbox-exec`。

```sh
make proto
make reset
make run
```

另一个终端里可执行：

```sh
curl -sS -c /tmp/vuln_test.cookie \
  -X POST http://127.0.0.1:28080/api/session/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"ethan@atlas.local","password":"Demo123!"}'
```

更完整的启动说明见 [docs/start-local.md](/Users/wayne/GitHub/vuln_test/docs/start-local.md)。

## 常用命令

```sh
make proto
make reset
make run
make test
make oracle-smoke
make oracle-all
make scan-budget
make verify-metrics
```

## 目录概览

- `cmd/platform`：服务入口
- `internal/`：业务与内部处理实现
- `proto/`：内部处理契约
- `docs/`：业务向说明文档
- `oracle/`：回归与验证工件
- `var/`：运行时目录
