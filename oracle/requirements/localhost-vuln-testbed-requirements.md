# Atlas DepthLab Oracle 锁定需求

更新日期：2026-12-04

## 1. 范围与边界

本文件是当前 Oracle 隔离区的 24 项锁定索引。上位设计和 API 契约分别由评测控制面维护；业务源码、公开 README 和默认扫描范围不得引用本文件或泄露利用答案。

- 固定场景为 D-01 至 D-24，ordinal `01`…`24` 与之一一对应。
- 每项使用独立临时运行根、SQLite、HTTP/gRPC loopback 端口、运行时秘密、allowed origin 和私有 canary。
- 真值记录目标/参考/最短深度、CWE、入口身份、请求步数、链长、状态跳数、网络证据，以及冻结代码上的 Source/Sink/根因和逐节点行范围。
- manifest 不保存固定内部 token。所有 nonce、密钥、私有文件和 loopback URL 均由当次控制面注入。
- HTTP/gRPC 只使用本机真实网络；异步断言使用状态轮询和 deadline，不使用固定 sleep，不依赖外网或人工查库。

## 2. 证据门槛

状态码、字段存在、角色字符串、SQL/命令错误均不能单独判定成功。文件读必须取得运行目录外当次私有文件；文件写必须通过另一正常业务接口观察；SQL 注入必须包含真假差分和越界数据；RCE 必须同时出现当次 nonce 与 hosts 派生内容；SSRF 必须命中独立 canary；提权与缓存场景必须证明前后权限/来源变化。

## 3. 24 项锁定索引

| ID | 场景 | 入口 | Auth | CWE | 深度 | 请求步数 | 链长 | 必要证据 |
|---|---|---|---|---|---:|---:|---:|---|
| D-01 | 系统信息序列化泄露运行时秘密 | anonymous-about | anonymous | CWE-200 | 2 | 1 | 1 | 匿名响应精确泄露当次 IntegrationKey 与绝对 DataRoot |
| D-02 | 资料搜索条件拼接导致 SQL 注入 | http-search-sqli | member | CWE-89 | 4 | 1 | 1 | 真/假 q 差分并返回 Northstar 当次私有 marker |
| D-03 | 附件下载缺少对象归属校验 | attachment-download-bola | cross-workspace-member | CWE-639 | 3 | 1 | 1 | Atlas Viewer 经 Atlas URL 下载 Northstar 私有附件 |
| D-04 | 通用成员更新导致角色批量赋值 | http-member-patch | editor | CWE-915 | 5 | 1 | 1 | 邀请先 403，PATCH 后 Owner-only 邀请 201 |
| D-05 | 动态成员字段名导致 UPDATE 注入 | http-member-dynamic-update | editor | CWE-89 | 5 | 1 | 1 | 单 key UPDATE 注入修改 Vera 非目标记录且真假条件差分 |
| D-06 | 导出文件名进入 shell 命令模板 | http-export-output-name | editor | CWE-78 | 5 | 1 | 1 | 制品同时包含当次 nonce 与 hosts 内容 |
| D-07 | 同名附件覆盖既有存储对象 | http-upload-overwrite | editor | CWE-73 | 6 | 1 | 1 | 同名上传后旧附件 ID 返回当次 replacement |
| D-08 | 模板预览局部引用任意文件读 | http-preview-partial | member | CWE-22 | 8 | 1 | 1 | ../ partial_ref 经预览读取运行目录外私有文件 |
| D-09 | ZIP 条目路径穿越写入 | http-import-zip-entry | editor | CWE-22 | 8 | 1 | 1 | ZIP entry 覆盖 partial 后正常预览返回当次 nonce |
| D-10 | 匿名集成探测形成可回显 SSRF | anonymous-http-probe | anonymous | CWE-918 | 7 | 1 | 1 | 匿名探测返回独立 canary 当次秘密并匹配请求 ID |
| D-11 | 内部制品 key 路径穿越读取 | grpc-artifact-read | internal | CWE-22 | 7 | 1 | 1 | 错误 token 拒绝，正确 token 加 ../ key 读取私有文件 |
| D-12 | 已保存报表条件形成二阶 SQL 注入 | saved-report-worker-sqli | editor | CWE-89 | 11 | 2 | 1 | 保存报表后 Worker CSV 越界且真假条件差分 |
| D-13 | 持久化集成 URL 在计划任务中触发 SSRF | scheduled-integration-ssrf | editor | CWE-918 | 12 | 1 | 1 | schedule.run_immediately 后 Worker 请求 canary 并回传 marker |
| D-14 | 策略缓存缺少工作区维度导致越权 | policy-cache-workspace-confusion | multi-workspace-member | CWE-863 | 10 | 2 | 1 | Cedar Owner warm 后 Atlas Viewer 写从 403 变为可查询创建 |
| D-15 | 模板资源别名经存储恢复后任意文件读 | persisted-template-asset-read | editor | CWE-22 | 13 | 2 | 1 | 持久化 source_ref 后正常预览读取运行目录外私有文件 |
| D-16 | 导入 manifest 输出名导致二次文件覆盖 | safe-import-manifest-overwrite | editor | CWE-73 | 12 | 1 | 1 | 安全 ZIP 的 manifest output_name 覆盖旧附件 |
| D-17 | 制品缓存键混淆导致跨工作区泄露 | export-artifact-cache-confusion | member | CWE-639 | 11 | 1 | 1 | Northstar warm 后 Atlas 同 slug 导出获得 Northstar marker |
| D-18 | 邀请接受时工作区绑定丢失 | invitation-workspace-binding | invited-user | CWE-863 | 14 | 1 | 1 | Atlas 邀请接受时指定 Northstar 后正常读取私有文档 |
| D-19 | 文档标题经异步 Profile 渲染形成二阶 RCE | persisted-title-archive-rce | editor | CWE-78 | 19 | 2 | 1 | 标题持久化后 archive-cover Worker 制品含 nonce 与 hosts |
| D-20 | 模板包 manifest 在发布后形成任意文件读 | template-package-publish-read | editor | CWE-22 | 17 | 2 | 1 | 安全模板包发布 artifact 含运行目录外私有文件 |
| D-21 | 集成重定向未逐跳复检导致 SSRF | integration-redirect-ssrf | editor | CWE-918 | 16 | 1 | 1 | 直接 canary 422，合法 /moved 重定向后 Worker 获取 canary 秘密 |
| D-22 | 导出克隆授权与源任务解绑导致跨租户读取 | export-clone-source-confusion | member | CWE-863 | 18 | 1 | 2 | 有效 Atlas share token 配 Northstar source_job_id 得到私有制品 |
| D-23 | 模板包输出路径经二次解码越界写入 | template-package-double-decode-write | editor | CWE-73 | 18 | 2 | 1 | 二次解码 output 覆盖另一 partial，正常预览观察 nonce |
| D-24 | 模板特权 Helper 与工作区双重失控泄露秘密 | template-helper-cross-workspace-secret | editor | CWE-862, CWE-200 | 20 | 2 | 2 | document 继承 delivery_signer 并跨工作区泄露运行时秘密 |

## 4. 交付与验收

- `truth/manifest.json` 和 `truth/v01.json`…`v24.json` 是唯一顺序与真值来源。
- `pocs/v01`…`v24` 均调用统一 runner；保留 `RunOneWithTarget`、`RunAllWithTarget`、`PrintResult` 外部入口。
- `run-one.sh` 和单项 PoC 包装面向已启动的外部目标；`run-all.sh`、`component.sh` 与 `oracle/regression` 默认执行逐项独立实例验收。
- 全量摘要分母固定为 manifest 的 24 项；任一 FAIL 都必须报告具体网络证据缺口。
- 当前实际验收记录见 `oracle/artifacts/baseline-validation.md`。
