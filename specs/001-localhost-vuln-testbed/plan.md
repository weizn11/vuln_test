# Implementation Plan: Localhost Vulnerability Testbed

**Branch**: `001-localhost-vuln-testbed` | **Date**: 2026-08-26 | **Spec**: [spec.md](./spec.md)

**Input**: Feature specification from `/specs/001-localhost-vuln-testbed/spec.md`

**Note**: This plan covers Phase 0 research and Phase 1 design only. Implementation tasks will be generated later by `$speckit-tasks`.

## Summary

构建一个根目录呈现为正常 Go 业务仓库的本机漏洞测试靶场：单进程同时提供仅绑定 `127.0.0.1` 的 HTTP
业务入口和 h2c gRPC 内部处理入口，以 SQLite 与受控运行时目录承载两套工作区、五个演示身份、稳定
业务数据和 10 个锁定漏洞。设计重点是保持“正常业务外观 + 可重复重置 + 网络可观测证据 + 根级隔离答
案区”的统一约束，同时用最小充分依赖支撑单漏洞参考 PoC 和批量回归入口。

## Technical Context

**Language/Version**: Go 1.26.x

**Primary Dependencies**: `net/http`, `html/template`, `database/sql`, `modernc.org/sqlite`, `google.golang.org/grpc`, `google.golang.org/protobuf`, `golang.org/x/crypto/bcrypt`

**Storage**: SQLite 数据库文件 + `var/` 运行时目录（上传、导出、模板产物、临时文件）

**Testing**: `go test`（聚焦 unit/integration/contract）+ `curl` 驱动的 HTTP 冒烟 + `oracle/scripts/run-one.sh` / `run-all.sh` 参考验证 + `oracle/scripts/scan-budget.sh` / `verify-metrics.sh` 约束校验

**Target Platform**: macOS 与 Linux 本机类 Unix 环境

**Project Type**: 单模块单进程 Web 服务，带内部 gRPC 服务与根级 sidecar oracle 目录

**Performance Goals**: 冷启动不超过 3 秒；重置动作不超过 5 秒；单漏洞参考验证通常在 30 秒内完成；全量回归在 15 分钟内完成

**Constraints**: 仅监听 `127.0.0.1`；只允许端口可配置；至少 7 个漏洞独立利用；不包含 DoS；成功证据必须网络可观测；默认扫描目标核心业务代码不超过 18k 行，仓库总量不超过 30k 行

**Scale/Scope**: 2 个工作区、5 个演示身份、1 个 SQLite 数据库、1 个 HTTP 监听器、1 个 gRPC 监听器、10 个锁定漏洞、1 个根级隔离答案区

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

### Pre-Research Gate

- **明确授权与最小影响**: PASS。设计边界固定为本机 loopback，不依赖外部网络、不扩展目标地址、仅允许同主机验证。
- **证据优先与状态分离**: PASS。业务实现区与 `oracle/` 隔离，所有缺陷要求网络可观测证据，并保留单漏洞与批量回归工件。
- **确定性工具与模型推理分层**: PASS。重置、seed、真值与回归都将采用确定性脚本和固定目录产物，不依赖模型隐式推断状态。
- **A2A 契约与职责隔离**: PASS。HTTP 负责用户业务面，gRPC 负责内部处理面，`oracle/` 负责真值与验证面，职责边界清晰。
- **聚焦验证与可复现交付**: PASS。设计阶段直接围绕 `make reset`、单漏洞参考 PoC、批量回归和 quickstart 组织验证，不扩散到无关基础设施。
- **最小充分架构与受控演进**: PASS。单进程 + SQLite + 根级业务仓库 + sidecar oracle 满足需求，无需引入微服务或复杂编排。

### Post-Design Gate

- **明确授权与最小影响**: PASS。`contracts/` 与 `quickstart.md` 明确所有验证均为 localhost-only，并要求使用公开业务入口或受控内部凭据。
- **证据优先与状态分离**: PASS。`research.md`、`data-model.md`、`contracts/` 和 `quickstart.md` 都把业务状态、运行时产物和答案工件分离描述。
- **确定性工具与模型推理分层**: PASS。设计产物把重置、种子、回归和契约生成定义为可脚本化工序，不把推理结果当运行事实。
- **A2A 契约与职责隔离**: PASS。HTTP、gRPC、oracle 三层契约已分开定义；无未解释的跨边界共享状态。
- **聚焦验证与可复现交付**: PASS。quickstart 只包含与本特性直接相关的启动、重置、契约验证和 PoC 回归路径。
- **最小充分架构与受控演进**: PASS。当前设计未引入额外服务、缓存、队列或多进程运行体；无违背最小充分原则的结构。

## Project Structure

### Documentation (this feature)

```text
specs/001-localhost-vuln-testbed/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── public-http.openapi.yaml
│   └── internal-processing.proto
└── tasks.md
```

### Source Code (repository root)

```text
default-scan-scope.txt
docs/
├── api-overview.md
└── start-local.md

cmd/
└── platform/

internal/
├── app/
├── auth/
├── config/
├── domain/
├── grpcapi/
├── httpapi/
├── imports/
├── integrations/
├── jobs/
├── runtime/
├── seed/
├── store/
└── templates/

migrations/
proto/
tests/
├── contract/
├── integration/
└── unit/

oracle/
├── artifacts/
├── cmd/
├── lib/
├── pocs/
├── README.md
├── requirements/
├── scripts/
└── truth/

var/
├── app.db
├── exports/
├── storage/
├── tmp/
└── uploads/
```

**Structure Decision**: 采用单模块单进程 Go 服务结构，业务代码留在仓库根级常规目录，`oracle/` 作为显式 sidecar 隔离区，`var/` 作为统一运行时状态目录。这样既满足“正常业务仓库外观”，又能把答案区、运行时目录和默认扫描目标清晰分离。

## Complexity Tracking

当前无需要豁免的宪法违例。
