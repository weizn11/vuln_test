# Data Model

## 1. 建模边界

本数据模型分为两部分：

- 业务运行态：服务在默认扫描目标中维护的数据与运行时资源
- Oracle 验证态：隔离答案区中的真值、参考 PoC 与回归配置

二者必须物理分离；业务数据库和运行时目录不能直接承载答案元数据。

## 2. 业务实体

### Workspace

| Field | Type | Notes |
|---|---|---|
| id | identifier | 稳定主键 |
| slug | string | 全局唯一，参与路径与下载范围表达 |
| name | string | 面向 README 与业务 UI 的正常名称 |
| status | enum | `active`, `archived` |
| created_at | datetime | 审计时间 |

**Relationships**

- 一个 Workspace 拥有多个 Membership、Document、Template、ImportBatch、ExportJob、IntegrationEndpoint

**Validation Rules**

- `slug` 必须唯一
- `name` 在种子数据中固定
- 非 `active` 工作区不参与正常演示流

### User

| Field | Type | Notes |
|---|---|---|
| id | identifier | 稳定主键 |
| email | string | 全局唯一，作为登录名 |
| password_hash | string | 公开演示密码的哈希 |
| display_name | string | 正常业务显示名 |
| status | enum | `active`, `disabled` |

**Relationships**

- 一个 User 可拥有多个 Membership
- 一个 User 可拥有多个 Session

**Validation Rules**

- `email` 必须唯一
- 种子用户总数固定为 5

### Membership

| Field | Type | Notes |
|---|---|---|
| id | identifier | 稳定主键 |
| workspace_id | identifier | 所属工作区 |
| user_id | identifier | 关联用户 |
| role | enum | `owner`, `editor`, `viewer` |
| profile_json | json | 正常资料与偏好设置载体 |
| status | enum | `active`, `invited`, `revoked` |

**Relationships**

- 每个 Membership 隶属一个 Workspace 和一个 User

**Validation Rules**

- `(workspace_id, user_id)` 必须唯一
- `role` 仅允许三类固定角色

### Session

| Field | Type | Notes |
|---|---|---|
| id | identifier | 作为 Session Cookie 的服务端索引 |
| user_id | identifier | 登录用户 |
| workspace_id | identifier | 当前工作区上下文 |
| created_at | datetime | 会话创建时间 |
| expires_at | datetime | 会话过期时间 |
| status | enum | `active`, `expired`, `revoked` |

**State Transitions**

- `active` -> `expired`
- `active` -> `revoked`

### Document

| Field | Type | Notes |
|---|---|---|
| id | identifier | 稳定主键 |
| workspace_id | identifier | 所属工作区 |
| slug | string | 业务可读标识 |
| title | string | 正常显示标题 |
| body_source | text | 资料原始内容 |
| template_id | identifier | 可选关联模板 |
| owner_membership_id | identifier | 创建者 |
| visibility | enum | `workspace`, `private` |
| status | enum | `draft`, `published`, `archived` |

**Relationships**

- 一个 Document 可拥有多个 Attachment
- 一个 Document 可触发多个 ExportJob

### Attachment

| Field | Type | Notes |
|---|---|---|
| id | identifier | 稳定主键 |
| workspace_id | identifier | 所属工作区 |
| document_id | identifier | 可选关联资料 |
| original_name | string | 上传或导入原名 |
| content_type | string | 业务显示用途 |
| storage_key | string | 运行时目录中的相对定位 |
| size_bytes | integer | 文件大小 |
| checksum | string | 完整性元数据 |
| source_kind | enum | `upload`, `import`, `generated` |

**Validation Rules**

- `storage_key` 默认应落在该工作区授权范围内
- `source_kind` 决定文件进入系统的业务路径

### Template

| Field | Type | Notes |
|---|---|---|
| id | identifier | 稳定主键 |
| workspace_id | identifier | 所属工作区 |
| name | string | 正常模板名称 |
| engine | enum | 固定模板引擎类型 |
| entrypoint | string | 模板入口标识 |
| partial_ref | string | 局部引用或布局引用 |
| preview_source | text | 预览输入样本 |
| created_by | identifier | 创建成员 |

**Validation Rules**

- `name` 在工作区内唯一
- `entrypoint` 与 `partial_ref` 是路径/渲染类缺陷的重要载体

### ImportBatch

| Field | Type | Notes |
|---|---|---|
| id | identifier | 稳定主键 |
| workspace_id | identifier | 所属工作区 |
| archive_name | string | 导入包名称 |
| submitted_by | identifier | 提交成员 |
| import_kind | enum | `attachments`, `templates`, `documents` |
| staging_key | string | 临时存放位置 |
| status | enum | `uploaded`, `unpacked`, `applied`, `failed` |
| created_at | datetime | 提交时间 |
| finished_at | datetime | 完成时间 |

**State Transitions**

- `uploaded` -> `unpacked`
- `unpacked` -> `applied`
- `uploaded` -> `failed`
- `unpacked` -> `failed`

### ExportJob

| Field | Type | Notes |
|---|---|---|
| id | identifier | 稳定主键 |
| workspace_id | identifier | 所属工作区 |
| document_id | identifier | 可选关联资料 |
| requested_by | identifier | 请求成员 |
| format | enum | `html`, `pdf`, `bundle`, `snapshot` |
| profile_name | string | 导出配置名 |
| parameter_blob | json | 业务提交的处理参数 |
| status | enum | `queued`, `running`, `completed`, `failed` |
| result_key | string | 结果产物定位 |
| created_at | datetime | 创建时间 |
| finished_at | datetime | 完成时间 |

**State Transitions**

- `queued` -> `running`
- `running` -> `completed`
- `running` -> `failed`

### ExportArtifact

| Field | Type | Notes |
|---|---|---|
| id | identifier | 稳定主键 |
| job_id | identifier | 来源任务 |
| workspace_id | identifier | 所属工作区 |
| storage_key | string | 产物路径 |
| download_token | string | 公开下载或历史引用标识 |
| content_type | string | 下载展示用途 |
| created_at | datetime | 产物生成时间 |

### IntegrationEndpoint

| Field | Type | Notes |
|---|---|---|
| id | identifier | 稳定主键 |
| workspace_id | identifier | 所属工作区 |
| kind | enum | `webhook`, `fetcher`, `preview` |
| display_name | string | 正常业务名称 |
| target_url | string | 测试目标 |
| shared_secret | string | 可选鉴权材料 |
| status | enum | `active`, `disabled` |

### ProbeRun

| Field | Type | Notes |
|---|---|---|
| id | identifier | 稳定主键 |
| integration_id | identifier | 关联集成配置 |
| workspace_id | identifier | 所属工作区 |
| requested_by | identifier | 可为空，匿名入口时为空 |
| probe_mode | enum | `head`, `fetch`, `callback-preview` |
| target_url | string | 实际探测目标 |
| result_summary | text | 可公开查看的探测结果摘要 |
| evidence_key | string | 结果产物相对定位 |
| status | enum | `queued`, `running`, `completed`, `failed` |

## 3. 内部处理与凭据实体

### ProcessorCredential

| Field | Type | Notes |
|---|---|---|
| token_id | string | 凭据标识 |
| token_secret | string | metadata 中提交的凭据 |
| scope | enum | `artifact-read`, `export-run`, `probe-run`, `full` |
| workspace_binding | string | 可为空，表示是否绑定工作区 |
| status | enum | `active`, `revoked` |

**Notes**

- 不在 README 或业务向导文档公开
- 在重置时固定重建
- 仅供 `oracle/` 和受控内部处理调用使用

## 4. 运行时目录对象

### Runtime Paths

| Path | Purpose |
|---|---|
| `var/app.db` | SQLite 主数据库 |
| `var/storage/` | 资料与模板相关持久文件 |
| `var/uploads/` | 上传与导入临时文件 |
| `var/exports/` | 导出结果与处理产物 |
| `var/tmp/` | 探测、渲染与中间过程文件 |

**Invariants**

- 重置动作会删除并重建整个 `var/` 受控状态
- 正常业务路径默认只应触达受控子目录
- 文件类漏洞允许突破这些约束，但官方验证仍需依赖网络可观测证据

## 5. Oracle 实体

### TruthRecord

| Field | Type | Notes |
|---|---|---|
| vuln_id | string | `V-01` 到 `V-10` |
| difficulty_rank | integer | `1` 最难，`10` 最易 |
| title | string | 官方名称 |
| entry_surface | string | HTTP / gRPC / 链式 |
| prerequisite_identity | string | 匿名、普通成员、内部处理上下文 |
| primary_outcome | string | 文件读、写、信息泄露、RCE 等 |
| proof_type | string | 响应、下载、后续查询、运行时产物 |
| independent | boolean | 是否独立利用 |

### PocScenario

| Field | Type | Notes |
|---|---|---|
| vuln_id | string | 对应 TruthRecord |
| script_name | string | 参考 PoC 入口名 |
| required_inputs | json | 端口、公开账号、内部凭据等 |
| expected_artifacts | json | 成功后应出现的关键证据 |

## 6. 适合作为漏洞承载体的字段

以下字段在保持正常业务外观的同时，最适合作为锁定漏洞的承载点：

- `Template.entrypoint`, `Template.partial_ref`, `Template.preview_source`
- `ImportBatch.archive_name`, `ImportBatch.staging_key`
- `ExportJob.profile_name`, `ExportJob.parameter_blob`, `ExportJob.result_key`
- `ExportArtifact.download_token`, `ExportArtifact.storage_key`
- `IntegrationEndpoint.target_url`, `ProbeRun.target_url`, `ProbeRun.probe_mode`
- `Membership.profile_json`
- `Attachment.original_name`, `Attachment.storage_key`

这些字段在 `tasks.md` 阶段应映射到具体实现任务，但不能破坏它们的正常业务语义。
