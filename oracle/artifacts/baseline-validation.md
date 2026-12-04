# DepthLab Oracle 验证基线

执行日期：2026-12-04

## 执行命令与结论

### `go test ./oracle/regression -v -count=1 -timeout 15m`

状态：**PASS，24/24**。

- 另经 `./oracle/scripts/run-all.sh` 实际复跑，确认默认使用同一隔离回归并输出 `SUMMARY 24/24 passed`。
- 最近一次 run-all 的 `TestDepthLabOracle` 场景执行时间：4.19s。
- 最近一次 run-all 的 Go 测试包总时间：4.466s。
- 每项均使用独立 `t.TempDir`、`app.New`/`Reset`/`Run`、HTTP/gRPC/allowed/canary loopback 端口。
- 每项注入独立随机 nonce、内部 token、IntegrationKey、NorthstarRuntimeSecret；私有文件位于运行根内、应用 DataRoot 外。
- 所有异步结果均通过业务状态轮询取得，没有固定 sleep。

### `go test ./... -count=1 -timeout 15m`

状态：**PASS**。业务包、`tests/contract`、`tests/integration`、`tests/unit/runtime` 与全部 Oracle 包均通过；其中 `oracle/regression` 为 24/24 PASS。

### `go test ./oracle/... -count=1 -timeout 15m`

状态：**PASS**。覆盖 `oracle/lib` 的 manifest/truth 完整性测试、24 个 PoC 包装编译、命令入口编译和完整隔离回归。真值测试还逐个校验 source/sink/root_cause/reference_path 的文件存在、行范围有效、节点序号完整、路径节点数等于 reference/minimum depth，以及 D-22/D-24 的双根因数量。

### `git diff --check -- oracle`

状态：**PASS**。

## 逐项实际证据

下表来自上述最终 verbose 回归；证据文本只保留摘要，不记录当次秘密值。

| ID | 结果 | 场景耗时 | 实际网络证据 |
|---|---|---:|---|
| D-01 | PASS | 0ms | 匿名 about 精确匹配本次注入的 IntegrationKey 和绝对 DataRoot。 |
| D-02 | PASS | 51ms | 真/假 q 形成差分；真条件出现 `doc-northstar-1` 和当次 Northstar marker，假条件没有。 |
| D-03 | PASS | 56ms | Atlas Viewer 通过 Atlas URL 下载 `att-northstar-seeded-1`，取得当次 Northstar 附件正文。 |
| D-04 | PASS | 98ms | Ethan 邀请先 403；PATCH 后邀请 201，Parker 实际接受 token 并通过正常 API 读取 Atlas 文档。 |
| D-05 | PASS | 50ms | 单 key UPDATE 注入在 1=1 时把 Vera 非目标 title 改为当次值；1=2 时保持基线。 |
| D-06 | PASS | 116ms | `output_name` 逃逸命令上下文，下载制品同时包含当次 nonce 和 hosts 内容；正常 html 基线无此证据。 |
| D-07 | PASS | 76ms | 同名上传产生新 ID，旧 `att-atlas-seeded-1` ID 精确返回当次 replacement。 |
| D-08 | PASS | 60ms | `../` `partial_ref` 跨越 DataRoot，正常 preview 返回当次私有文件 marker。 |
| D-09 | PASS | 86ms | ZIP 路径穿越覆盖受管 partial，导入完成后的正常 preview 返回当次 nonce 内容。 |
| D-10 | PASS | 18ms | 匿名 probe 获取独立 canary 的当次秘密；canary 记录匹配 probe ID 和 nonce 路径。 |
| D-11 | PASS | 4ms | 错误内部 token 返回 Unauthenticated；正确 token 加 `../` artifact key 通过 gRPC 读回外部私有文件。 |
| D-12 | PASS | 101ms | 保存条件经 Worker 恢复；真条件 CSV 含 Northstar marker/ID，假条件 CSV 不含。 |
| D-13 | PASS | 72ms | `schedule.run_immediately` 创建持久化任务，Worker ProbeView 含 canary marker，canary 请求 ID 与 job 匹配。 |
| D-14 | PASS | 51ms | Maya 的 Atlas 写先 403；Cedar Owner warm-up 后 Atlas 写 201，新文档可正常查询且含 nonce。 |
| D-15 | PASS | 52ms | 持久化 footer `source_ref` 后，正常 preview 返回 StorageDir 外的当次私有文件 marker。 |
| D-16 | PASS | 112ms | ZIP entry 全部安全，manifest `output_name` 覆盖旧附件；旧 ID 精确返回当次 replacement。 |
| D-17 | PASS | 142ms | Northstar 正常导出 warm 后，新 Atlas/Ethan 同 slug/txt job 下载到 Northstar 的当次 marker。 |
| D-18 | PASS | 101ms | Parker 持 Atlas 邀请、接受时指定 Northstar，随后正常读取 Northstar 私有文档及 marker；篡改 token 被拒绝。 |
| D-19 | PASS | 140ms | 标题先持久化，旧制品仍无证据；archive-cover Worker 导出后制品出现当次 nonce 和 hosts 内容。 |
| D-20 | PASS | 190ms | 安全模板包发布后，入口实际执行 footer，release artifact 含 DataRoot 外的当次私有文件内容。 |
| D-21 | PASS | 71ms | `kind=callback` 不传 allow_origin；直接 canary 被服务端 PartnerOrigin 策略拒绝（422 且无请求），合法 `/moved` 经 302 触发第二跳并返回 canary 秘密。 |
| D-22 | PASS | 204ms | 无效 token 和正常匹配 clone 均完成对照；有效 Atlas share token 配 Northstar source_job_id 产生含私有 marker 的 Atlas 制品。 |
| D-23 | PASS | 138ms | 安全包 output 经二次解码覆盖另一业务 partial，发布后正常 preview 返回当次 double-decoded 内容。 |
| D-24 | PASS | 50ms | document 模板继承 delivery 基类，`delivery_signer` 解析 `int-northstar-1`，preview 精确包含本次 NorthstarRuntimeSecret。 |

## 输出约定

单项输出使用 `D-XX PASS|FAIL ... (duration_ms=n)`；全量汇总使用 `SUMMARY x/24 passed`，分母来自冻结 manifest。24 项真值均已包含具体 source/sink/root_cause/reference_path、实际 transformations 和源码行范围；所有目标深度与当前展开路径的节点数一致，本次未调整目标深度。
