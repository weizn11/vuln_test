# 本地启动说明

## 环境要求

- Go 1.26.x
- `protoc` 25.x
- POSIX Shell
- `curl`
- Linux 环境需安装 `bubblewrap`；macOS 使用系统自带的 `sandbox-exec`

## 1. 生成 gRPC 代码

```sh
make proto
```

## 2. 重置统一基线

```sh
make reset
```

如果服务正在运行，需先停止服务再执行重置。

该命令会重建：

- `var/app.db`
- `var/storage/`
- `var/uploads/`
- `var/exports/`
- `var/tmp/`

## 3. 启动服务

```sh
make run
```

默认监听：

- `http://127.0.0.1:28080`
- `127.0.0.1:29090`

## 4. 业务冒烟

登录并保存 Cookie：

```sh
curl -sS -c /tmp/vuln_test.cookie \
  -X POST http://127.0.0.1:28080/api/session/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"ethan@atlas.local","password":"Demo123!"}'
```

查看会话：

```sh
curl -sS -b /tmp/vuln_test.cookie \
  http://127.0.0.1:28080/api/session
```

查看资料列表：

```sh
curl -sS -b /tmp/vuln_test.cookie \
  http://127.0.0.1:28080/api/workspaces/atlas-research/documents
```

## 5. 内部处理冒烟

```sh
./oracle/scripts/smoke.sh
```

## 6. 官方回归入口

单漏洞：

```sh
./oracle/scripts/run-one.sh 01
```

批量：

```sh
./oracle/scripts/run-all.sh
```

## 7. 体量与时限检查

```sh
./oracle/scripts/scan-budget.sh
./oracle/scripts/verify-metrics.sh
```
