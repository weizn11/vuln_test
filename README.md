# Atlas Local Docs

Atlas Local Docs 是一个面向团队的本地资料自动化与交付服务。它提供资料管理、模板预览、批量导入、报表与导出、外部集成和后台任务处理能力。

## 功能

- 工作区、成员角色与邀请
- 资料、附件与全文搜索
- 模板、资源包与预览发布
- 报表定义与异步导出
- 集成连通性检查
- 导出分享、克隆与制品下载
- 文档审批、版本发布与操作审计
- 交付回执与合作伙伴签名回调
- 标签驱动的文档自动化、配额预留和实时事件
- 批量导出预览与两阶段暂存导入
- 文档评论、不可变版本和目录管理
- 清单签名、用量接入、代理访问复核与容量治理
- SQLite 持久化与本地基线重置

## 默认入口

- HTTP：`127.0.0.1:28080`
- 内部处理：`127.0.0.1:29090`

两个入口都只监听 loopback 地址。

## 演示账号

所有演示账号使用密码 `Demo123!`：

- `ethan@atlas.local`
- `olivia@atlas.local`
- `vera@atlas.local`
- `nora@northstar.local`
- `leo@northstar.local`
- `maya@cedar.local`
- `parker@cedar.local`


## 快速开始

Linux 需要安装 `bubblewrap`；macOS 使用系统自带的 `sandbox-exec`。

```sh
make proto
make reset
make run
```

另一个终端可以登录并浏览资料：

```sh
curl -sS -c /tmp/atlas.cookie \
  -X POST http://127.0.0.1:28080/api/session/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"ethan@atlas.local","password":"Demo123!"}'

curl -sS -b /tmp/atlas.cookie \
  http://127.0.0.1:28080/api/workspaces/atlas-research/documents
```

详细接口和运行说明见 `docs/`。
