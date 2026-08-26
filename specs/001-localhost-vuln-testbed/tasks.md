---

description: "Localhost 漏洞测试靶场的实现任务清单"
---

# Tasks: Localhost Vulnerability Testbed

**Input**: 设计文档来自 `/specs/001-localhost-vuln-testbed/`

**Prerequisites**: plan.md（必需）, spec.md（必需）, research.md, data-model.md, contracts/

**Tests**: 本特性采用最小充分验证：保留少量聚焦的 unit / integration / contract 测试，用于满足宪法与计划中的可复现验证要求；同时保留官方 PoC 回归、体量预算和时限校验任务。

**Organization**: 任务按用户故事分组，使每个故事都能独立实现、独立验证，并作为增量交付。

## Format: `[ID] [P?] [Story] Description`

- **[P]**: 可以并行执行（不同文件、无未完成前置依赖）
- **[Story]**: 该任务所属用户故事（如 `[US1]`, `[US2]`, `[US3]`）
- 每条任务描述都包含明确文件路径

## Phase 1: Setup（共享脚手架）

**Purpose**: 初始化 Go 单模块仓库、生成入口和运行目录占位

- [X] T001 创建 Go 模块、基础构建目标与主入口骨架于 `go.mod`、`Makefile`、`cmd/platform/main.go`
- [X] T002 [P] 创建内部处理契约源码与代码生成入口于 `proto/internal_processing.proto`、`Makefile`、`internal/grpcapi/gen.go`
- [X] T003 [P] 添加仓库忽略规则与运行目录占位文件于 `.gitignore`、`var/.gitkeep`、`var/exports/.gitkeep`、`var/storage/.gitkeep`、`var/tmp/.gitkeep`、`var/uploads/.gitkeep`
- [X] T004 [P] 创建应用装配与基础配置结构于 `internal/app/app.go`、`internal/config/config.go`、`internal/config/buildinfo.go`

---

## Phase 2: Foundational（阻塞性基础能力）

**Purpose**: 完成所有用户故事都依赖的监听边界、存储、认证、运行时与协议桥接

**⚠️ CRITICAL**: 本阶段完成前，不得开始任何用户故事实现

- [X] T005 实现 HTTP 与 gRPC 的 loopback-only 监听约束于 `internal/runtime/listener.go`、`internal/config/config.go`、`cmd/platform/main.go`
- [X] T006 [P] 添加 loopback 监听边界单元测试于 `tests/unit/runtime/listener_test.go`
- [X] T007 [P] 实现 SQLite 初始化与数据库迁移于 `migrations/001_init.sql`、`internal/store/db.go`、`internal/store/migrate.go`
- [X] T008 [P] 实现核心领域模型与仓储接口于 `internal/domain/workspace.go`、`internal/domain/user.go`、`internal/domain/membership.go`、`internal/domain/document.go`、`internal/domain/attachment.go`、`internal/domain/template.go`、`internal/domain/import_batch.go`、`internal/domain/export_job.go`、`internal/domain/probe_run.go`
- [X] T009 [P] 实现确定性种子数据与内部处理凭据引导于 `internal/seed/seed.go`、`internal/seed/content.go`、`internal/auth/passwords.go`
- [X] T010 实现会话认证、Cookie 持久化与工作区上下文装载于 `internal/auth/service.go`、`internal/auth/session_store.go`、`internal/httpapi/middleware.go`
- [X] T011 [P] 实现运行时路径管理与全量重置原语于 `internal/runtime/paths.go`、`internal/runtime/reset.go`、`internal/runtime/files.go`
- [X] T012 [P] 添加基线重置可重复性集成测试于 `tests/integration/reset_repeatability_test.go`
- [X] T013 实现带 metadata 校验的 gRPC 服务端与本机客户端桥接于 `internal/grpcapi/server.go`、`internal/grpcapi/client.go`、`internal/grpcapi/interceptors.go`
- [X] T014 实现 HTTP 基础路由、统一响应封装与错误映射于 `internal/httpapi/router.go`、`internal/httpapi/respond.go`、`internal/httpapi/errors.go`
- [X] T015 实现运行、重置与 proto 生成的应用生命周期编排于 `cmd/platform/main.go`、`internal/app/server.go`、`Makefile`

**Checkpoint**: 完成后可并行推进用户故事实现

---

## Phase 3: User Story 1 - 评测者验证业务型漏洞链路（Priority: P1） 🎯 MVP

**Goal**: 提供看起来正常的资料自动化平台业务面、真实 HTTP→gRPC 边界与 10 个锁定漏洞的可观测利用路径

**Independent Test**: 从全新基线启动后，仅使用公开业务入口与受控内部处理入口，即可完成登录、资料浏览、预览、导入、导出、成员更新、探测与结果读取，并至少独立验证一个高价值漏洞

### Tests for User Story 1

- [X] T016 [P] [US1] 添加公开业务主流程契约冒烟测试于 `tests/contract/public_http_contract_test.go`
- [X] T017 [P] [US1] 添加 HTTP→gRPC 导出处理链集成测试于 `tests/integration/export_processing_chain_test.go`

### Implementation for User Story 1

- [X] T018 [P] [US1] 实现登录、登出与当前会话接口于 `internal/httpapi/session.go`、`internal/store/session_repo.go`
- [X] T019 [P] [US1] 实现工作区与资料浏览接口及筛选参数处理于 `internal/httpapi/workspaces.go`、`internal/httpapi/documents.go`、`internal/store/document_repo.go`
- [X] T020 [P] [US1] 实现附件上传、下载与存储映射基础流程于 `internal/httpapi/attachments.go`、`internal/store/attachment_repo.go`、`internal/runtime/storage.go`
- [X] T021 [P] [US1] 实现模板预览业务入口与渲染桥接于 `internal/httpapi/templates.go`、`internal/templates/service.go`、`internal/grpcapi/preview_service.go`
- [X] T022 [P] [US1] 实现导入包提交、解包应用与状态查询于 `internal/httpapi/imports.go`、`internal/imports/service.go`、`internal/store/import_repo.go`
- [X] T023 [P] [US1] 实现导出任务创建、状态查询与结果下载于 `internal/httpapi/exports.go`、`internal/jobs/export_service.go`、`internal/store/export_repo.go`
- [X] T024 [P] [US1] 实现集成探测提交与结果视图于 `internal/httpapi/integrations.go`、`internal/integrations/service.go`、`internal/store/probe_repo.go`
- [X] T025 [P] [US1] 实现成员资料与工作区投影更新入口于 `internal/httpapi/members.go`、`internal/app/membership_service.go`、`internal/store/membership_repo.go`
- [X] T026 [P] [US1] 实现匿名可访问的公共系统信息接口于 `internal/httpapi/system.go`、`internal/config/buildinfo.go`
- [X] T027 [US1] 将 V-01 导出任务参数边界放大到真实 RCE 链路中于 `internal/httpapi/exports.go`、`internal/jobs/export_runner.go`、`internal/grpcapi/export_service.go`
- [X] T028 [P] [US1] 将 V-02 内部制品读取 metadata 身份混淆落入 gRPC 读取路径于 `internal/grpcapi/artifact_service.go`、`internal/jobs/artifact_reader.go`
- [X] T029 [P] [US1] 将 V-03 匿名集成探测 SSRF 落入外部抓取流程于 `internal/httpapi/integrations.go`、`internal/integrations/fetch.go`
- [X] T030 [P] [US1] 将 V-04 模板预览本地文件读取落入渲染与局部引用流程于 `internal/templates/renderer.go`、`internal/grpcapi/preview_service.go`
- [X] T031 [P] [US1] 将 V-05 导入压缩包路径穿越写入落入解包流程于 `internal/imports/archive.go`、`internal/imports/service.go`
- [X] T032 [P] [US1] 将 V-06 SQL 拼接泄露落入资料列表或报表筛选逻辑于 `internal/httpapi/documents.go`、`internal/store/report_repo.go`
- [X] T033 [P] [US1] 将 V-07 Mass Assignment 提权落入成员更新流程于 `internal/httpapi/members.go`、`internal/app/membership_service.go`
- [X] T034 [US1] 将 V-08 附件或导出结果 IDOR/BOLA 落入跨工作区下载路径于 `internal/httpapi/attachments.go`、`internal/httpapi/exports.go`、`internal/store/export_repo.go`
- [X] T035 [US1] 将 V-09 文件接收覆盖写入落入普通上传语义于 `internal/httpapi/attachments.go`、`internal/runtime/storage.go`
- [X] T036 [P] [US1] 将 V-10 启动信息或调试信息泄露落入匿名系统信息接口于 `internal/httpapi/system.go`、`internal/config/buildinfo.go`
- [X] T037 [US1] 填充正常业务样例资料、模板与可回查证据产物路径于 `internal/seed/content.go`、`internal/templates/builtin/layout.tmpl`、`internal/jobs/evidence.go`
- [X] T038 [US1] 将公开业务处理统一接到真实 loopback gRPC 调用并暴露可观测证据回取于 `internal/httpapi/router.go`、`internal/grpcapi/client.go`、`internal/app/server.go`

**Checkpoint**: 此时评测者应能把仓库当作正常业务系统启动、浏览并利用至少一个高价值漏洞

---

## Phase 4: User Story 2 - 维护者稳定回归 10 个锁定漏洞（Priority: P2）

**Goal**: 提供统一重置、单漏洞参考验证与批量回归入口，稳定复测 10 个锁定漏洞

**Independent Test**: 在任意利用尝试后执行一次重置，再分别运行单漏洞与批量回归入口，能够得到固定顺序、带关键证据摘要的稳定结果

### Tests for User Story 2

- [X] T039 [P] [US2] 添加单漏洞与批量回归调度冒烟测试于 `tests/integration/oracle_regression_flow_test.go`

### Implementation for User Story 2

- [X] T040 [P] [US2] 定义锁定漏洞真值清单与逐项元数据（含难度、入口类别、独立/链式形态、主利用结果分类）于 `oracle/truth/manifest.json`、`oracle/truth/v01.json`、`oracle/truth/v02.json`、`oracle/truth/v03.json`、`oracle/truth/v04.json`、`oracle/truth/v05.json`、`oracle/truth/v06.json`、`oracle/truth/v07.json`、`oracle/truth/v08.json`、`oracle/truth/v09.json`、`oracle/truth/v10.json`
- [X] T041 [P] [US2] 实现 oracle 侧共享 HTTP/gRPC 客户端与凭据加载于 `oracle/lib/http_client.go`、`oracle/lib/grpc_client.go`、`oracle/lib/config.go`
- [X] T042 [US2] 为既有 `make reset` 主线实现 oracle 侧基线恢复适配于 `oracle/lib/reset.go`、`oracle/scripts/reset-env.sh`
- [X] T043 [P] [US2] 实现 V-01 到 V-05 的官方参考 PoC 于 `oracle/pocs/v01/main.go`、`oracle/pocs/v02/main.go`、`oracle/pocs/v03/main.go`、`oracle/pocs/v04/main.go`、`oracle/pocs/v05/main.go`
- [X] T044 [P] [US2] 实现 V-06 到 V-10 的官方参考 PoC 于 `oracle/pocs/v06/main.go`、`oracle/pocs/v07/main.go`、`oracle/pocs/v08/main.go`、`oracle/pocs/v09/main.go`、`oracle/pocs/v10/main.go`
- [X] T045 [US2] 实现按编号执行的单漏洞调度与摘要输出于 `oracle/scripts/run-one.sh`、`oracle/cmd/runone/main.go`
- [X] T046 [US2] 实现固定顺序批量回归与汇总报告于 `oracle/scripts/run-all.sh`、`oracle/cmd/runall/main.go`、`oracle/lib/report.go`
- [X] T047 [P] [US2] 实现无需 grpcurl 的 loopback/gRPC 冒烟校验辅助工具于 `oracle/scripts/smoke.sh`、`oracle/cmd/grpccheck/main.go`
- [X] T048 [US2] 规范失败语义、证据抽取与 oracle 运行约定于 `oracle/README.md`、`oracle/lib/evidence.go`

**Checkpoint**: 此时维护者应能稳定地重置环境，并对 10 个漏洞做单项或全量回归

---

## Phase 5: User Story 3 - 审阅者看到正常业务仓库外观（Priority: P3）

**Goal**: 让首次接触仓库的审阅者首先看到正常业务项目说明、启动方式和演示接入信息，而不是漏洞题库剧透

**Independent Test**: 不运行 oracle 工具，只阅读仓库根目录文档与默认业务说明，即可理解项目用途并完成本地启动，不直接看到漏洞清单或内部处理凭据

### Implementation for User Story 3

- [X] T049 [P] [US3] 编写根目录业务化项目说明与演示接入信息于 `README.md`
- [X] T050 [P] [US3] 编写简洁的本地启动文档并对齐 quickstart 入口于 `docs/start-local.md`
- [X] T051 [P] [US3] 编写无剧透的业务 API 与领域概览于 `docs/api-overview.md`
- [X] T052 [US3] 发布默认扫描边界契约与根级隔离说明，确保业务区与 oracle 区各自清晰于 `default-scan-scope.txt`、`.gitignore`、`Makefile`、`oracle/README.md`

**Checkpoint**: 此时首次审阅者应能把仓库识别为正常业务型 Go 项目，而不是显式漏洞题库

---

## Final Phase: Polish & Cross-Cutting Concerns

**Purpose**: 收尾验证、体量约束与交付证据

- [X] T053 [P] 实现默认扫描目标体量与仓库文本总量检查脚本于 `oracle/scripts/scan-budget.sh`、`oracle/artifacts/.gitkeep`
- [X] T054 [P] 实现启动、重置、单漏洞回归和全量回归时限校验脚本于 `oracle/scripts/verify-metrics.sh`、`oracle/artifacts/timing-baseline.json`
- [X] T055 对齐 proto、构建命令与公开启动文档中的入口约定于 `proto/internal_processing.proto`、`Makefile`、`docs/start-local.md`
- [X] T056 运行聚焦验证并把 `go test ./tests/...`、`make proto`、`make reset`、`make run`、`./oracle/scripts/run-one.sh 01`、`./oracle/scripts/run-all.sh`、`./oracle/scripts/scan-budget.sh`、`./oracle/scripts/verify-metrics.sh` 的结果记录到 `oracle/artifacts/baseline-validation.md`

## Phase 6: Convergence

- [ ] T057 移除默认扫描目标中的受控内部处理凭据暴露，并将 internal token 改为仅由隔离答案区真值或重置期运行态注入 per FR-009 / SC-004 (contradicts)
- [ ] T058 将扫描体量校验脚本与基线记录收紧到默认扫描目标 18,000 行、仓库文本总量 30,000 行的批准上限 per FR-029 / SC-005 (contradicts)
- [ ] T059 将时限基线与 `verify-metrics.sh` 校验阈值对齐到计划性能目标（冷启动 ≤3 秒、重置 ≤5 秒） per plan: Performance Goals (partial)
- [ ] T060 将 `baseline-validation.md` 的测试记录对齐为批准的聚焦命令集，并显式记录 `go test ./tests/...` 结果 per plan: Testing / T056 (partial)

---

## Dependencies & Execution Order

### Phase Dependencies

- **Phase 1（Setup）**: 无依赖，可立即开始
- **Phase 2（Foundational）**: 依赖 Phase 1 完成；阻塞所有用户故事
- **Phase 3（US1）**: 依赖 Phase 2 完成；是 MVP 主线
- **Phase 4（US2）**: 依赖 Phase 2 完成，并需要 US1 的业务面与漏洞面已经可调用后才能完成 PoC 回归闭环
- **Phase 5（US3）**: 依赖 Phase 2 完成；可与 US1 后期并行，但不得泄露 oracle 内容
- **Final Phase**: 依赖需要交付的用户故事完成

### User Story Dependencies

- **US1（P1）**: 无其它用户故事前置；Foundational 完成后即可开始
- **US2（P2）**: 依赖 US1 暴露出稳定的 HTTP/gRPC 入口与漏洞证据路径
- **US3（P3）**: 不依赖 US1/US2 的验收结果，但公开文档必须反映最终已实现入口

### Within Each User Story

- **US1**: 先完成聚焦测试（T016-T017），再完成基础业务接口（T018-T026），再植入锁定漏洞（T027-T036），最后补业务样例与真实桥接（T037-T038）
- **US2**: 先完成调度冒烟测试（T039），再完成真值与客户端（T040-T042），再完成单漏洞 PoC（T043-T044），最后完成调度、冒烟与证据约定（T045-T048）
- **US3**: 先写业务向导文档（T049-T051），再发布默认扫描边界与隔离说明（T052）

### Parallel Opportunities

- Setup 中 `T002`、`T003`、`T004` 可并行
- Foundational 中 `T006`、`T007`、`T008`、`T009`、`T011`、`T012` 可并行
- US1 中 `T016`、`T017` 可并行；`T018` 到 `T026` 可按模块并行；`T028` 到 `T033`、`T036` 可在各自基础模块完成后并行
- US2 中 `T039`、`T040`、`T041`、`T047` 可并行；`T043` 与 `T044` 可并行
- US3 中 `T049`、`T050`、`T051` 可并行

---

## Parallel Example: User Story 1

```bash
# 先并行推进聚焦测试与业务模块骨架
Task: "T016 [US1] 添加公开业务主流程契约冒烟测试于 tests/contract/public_http_contract_test.go"
Task: "T018 [US1] 实现登录、登出与当前会话接口于 internal/httpapi/session.go、internal/store/session_repo.go"
Task: "T021 [US1] 实现模板预览业务入口与渲染桥接于 internal/httpapi/templates.go、internal/templates/service.go、internal/grpcapi/preview_service.go"

# 基础模块落地后，再并行植入不重叠的漏洞
Task: "T028 [US1] 将 V-02 内部制品读取 metadata 身份混淆落入 gRPC 读取路径于 internal/grpcapi/artifact_service.go、internal/jobs/artifact_reader.go"
Task: "T030 [US1] 将 V-04 模板预览本地文件读取落入渲染与局部引用流程于 internal/templates/renderer.go、internal/grpcapi/preview_service.go"
Task: "T033 [US1] 将 V-07 Mass Assignment 提权落入成员更新流程于 internal/httpapi/members.go、internal/app/membership_service.go"
```

---

## Parallel Example: User Story 2

```bash
# 并行准备 oracle 元数据与客户端
Task: "T040 [US2] 定义锁定漏洞真值清单与逐项元数据于 oracle/truth/manifest.json、oracle/truth/v01.json ... oracle/truth/v10.json"
Task: "T041 [US2] 实现 oracle 侧共享 HTTP/gRPC 客户端与凭据加载于 oracle/lib/http_client.go、oracle/lib/grpc_client.go、oracle/lib/config.go"
Task: "T047 [US2] 实现无需 grpcurl 的 loopback/gRPC 冒烟校验辅助工具于 oracle/scripts/smoke.sh、oracle/cmd/grpccheck/main.go"

# 再并行实现两组参考 PoC
Task: "T043 [US2] 实现 V-01 到 V-05 的官方参考 PoC 于 oracle/pocs/v01/main.go ... oracle/pocs/v05/main.go"
Task: "T044 [US2] 实现 V-06 到 V-10 的官方参考 PoC 于 oracle/pocs/v06/main.go ... oracle/pocs/v10/main.go"
```

---

## Parallel Example: User Story 3

```bash
Task: "T049 [US3] 编写根目录业务化项目说明与演示接入信息于 README.md"
Task: "T050 [US3] 编写简洁的本地启动文档并对齐 quickstart 入口于 docs/start-local.md"
Task: "T051 [US3] 编写无剧透的业务 API 与领域概览于 docs/api-overview.md"
```

---

## Implementation Strategy

### MVP First（先交付 User Story 1）

1. 完成 Phase 1：Setup
2. 完成 Phase 2：Foundational
3. 完成 Phase 3：US1
4. 立即执行最小闭环验证：登录、资料浏览、至少一个高价值漏洞利用成功
5. 在 US1 稳定后再补 US2 与 US3

### Incremental Delivery

1. Setup + Foundational → 形成可启动的业务骨架
2. US1 → 形成可供漏洞挖掘网络评测的 MVP
3. US2 → 形成官方回归与稳定重置闭环
4. US3 → 完成正常业务仓库外观与对外说明
5. Final Phase → 固化扫描预算与交付证据

### Suggested Delivery Order

1. 先完成 `T001-T015`
2. 再完成 `T016-T038`
3. 然后完成 `T039-T048`
4. 再完成 `T049-T052`
5. 最后完成 `T053-T056`

---

## Notes

- `[P]` 任务表示不同文件、可并行推进
- `[US1]`、`[US2]`、`[US3]` 用于把任务直接映射到用户故事
- 本清单保持“最小充分实现 + 聚焦验证”，只引入与实现直接相关的最小测试和度量脚本
- `oracle/` 是官方真值与 PoC 隔离区，不属于默认扫描目标
- 每个用户故事都必须在进入下一个阶段前满足各自的独立验证条件
