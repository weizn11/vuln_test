# 本地运行说明

## 环境

- Go 1.26.x
- `protoc` 25.x 及对应 Go 插件
- POSIX Shell 与 `curl`
- Linux 安装 `bubblewrap`；macOS 使用 `sandbox-exec`
- 共享库目录默认为 `var/library`，可通过 `ATLAS_SHARED_LIBRARY_DIR` 调整
- 可信代理由 `ATLAS_TRUSTED_PROXIES` 按逗号配置，支持 IP、CIDR 或显式主机端口
- 容量限制和检查器分别通过 `ATLAS_CAPACITY_LIMIT`、`ATLAS_CAPACITY_INSPECTOR_URL` 配置

## 生成内部契约

```sh
make proto
```

## 初始化数据

```sh
make reset
```

重置会重建本地数据库、上传、模板资源、导出和临时目录。运行中的服务应先停止再重置。

## 启动

```sh
make run
```

默认地址：

- HTTP：`http://127.0.0.1:28080`
- 内部处理：`127.0.0.1:29090`

## 演示身份

| 工作区 | 账号 | 角色 |
|---|---|---|
| Atlas Research | `olivia@atlas.local` | Owner |
| Atlas Research | `ethan@atlas.local` | Editor |
| Atlas Research | `vera@atlas.local` | Viewer |
| Northstar Studio | `nora@northstar.local` | Owner |
| Northstar Studio | `leo@northstar.local` | Editor |
| Cedar Operations | `maya@cedar.local` | Owner |
| Cedar Operations | `parker@cedar.local` | Viewer |

演示密码均为 `Demo123!`。

## 基本调用

```sh
curl -sS -c /tmp/atlas.cookie \
  -X POST http://127.0.0.1:28080/api/session/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"ethan@atlas.local","password":"Demo123!"}'

curl -sS -b /tmp/atlas.cookie \
  http://127.0.0.1:28080/api/session

curl -sS -b /tmp/atlas.cookie \
  http://127.0.0.1:28080/api/workspaces/atlas-research/documents
```

内部处理接口只接受内部服务凭据。凭据由运行环境生成或注入，不在公开文档中提供。
