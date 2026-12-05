# API 与领域概览

## 领域对象

- Workspace：工作区边界
- Membership：成员身份、角色和偏好
- Invitation：限定邮箱、角色和工作区的邀请
- Document：资料正文、版本和附件
- Template：模板、继承关系、资源别名和预览
- TemplatePackage：可导入和发布的模板资源包
- SavedReport：保存的报表筛选条件
- Integration：回调地址与计划探测配置
- ProcessingJob：持久化处理任务
- ExportProfile：导出和归档设置
- Artifact：任务生成的制品
- ShareGrant：导出分享和克隆授权

## 会话与系统

- `POST /api/session/login`
- `POST /api/session/logout`
- `GET /api/session`
- `GET /api/system/about`

## 工作区、资料与成员

- `GET /api/workspaces`
- `GET|POST /api/workspaces/{workspaceSlug}/documents`
- `GET|PATCH /api/workspaces/{workspaceSlug}/documents/{documentId}`
- `GET /api/workspaces/{workspaceSlug}/members`
- `GET|PATCH /api/workspaces/{workspaceSlug}/members/{membershipId}`
- `POST /api/workspaces/{workspaceSlug}/invitations`
- `POST /api/invitations/accept`

## 附件与导入

- `POST /api/workspaces/{workspaceSlug}/attachments`
- `GET /api/workspaces/{workspaceSlug}/attachments/{attachmentId}/download`
- `POST /api/workspaces/{workspaceSlug}/imports`
- `GET /api/workspaces/{workspaceSlug}/imports/{batchId}`

导入支持资料、附件和模板包。附件清单用于关联安全解包的文件与业务资料。

## 模板与发布

- `POST /api/workspaces/{workspaceSlug}/templates`
- `PUT /api/workspaces/{workspaceSlug}/templates/{templateId}`
- `POST /api/workspaces/{workspaceSlug}/templates/{templateId}/preview`
- `PUT /api/workspaces/{workspaceSlug}/templates/{templateId}/assets/{alias}`
- `POST /api/workspaces/{workspaceSlug}/template-packages/{packageId}/publish`

模板使用 Go 文本模板语法。资源包通过导入接口上传，发布操作返回处理任务。

## 报表与导出

- `POST /api/workspaces/{workspaceSlug}/reports`
- `POST /api/workspaces/{workspaceSlug}/reports/{reportId}/exports`
- `POST /api/workspaces/{workspaceSlug}/exports`
- `GET /api/workspaces/{workspaceSlug}/exports/{jobId}`
- `GET /api/workspaces/{workspaceSlug}/exports/{jobId}/download`
- `POST /api/workspaces/{workspaceSlug}/exports/{jobId}/shares`
- `POST /api/workspaces/{workspaceSlug}/exports/clone`

`portable` Profile 用于普通文本导出，`archive-cover` 用于后台封面归档。

## 集成与任务状态

- `POST /api/workspaces/{workspaceSlug}/integrations`
- `POST /api/workspaces/{workspaceSlug}/integrations/probe`
- `GET /api/workspaces/{workspaceSlug}/integrations/{integrationId}`
- `GET /api/workspaces/{workspaceSlug}/integrations/{integrationId}/probes`
- `GET /api/workspaces/{workspaceSlug}/probes/{probeId}`
- `GET /api/workspaces/{workspaceSlug}/processing-jobs/{jobId}`
- `GET /api/workspaces/{workspaceSlug}/artifacts/{artifactId}/download`

异步任务状态依次为 `queued`、`running`、`completed` 或 `failed`。完成后可通过任务结果中的制品 ID 下载内容。

## 审批与发布

- `POST /api/workspaces/{workspaceSlug}/release-requests`
- `GET /api/workspaces/{workspaceSlug}/release-requests/{requestId}`
- `POST /api/workspaces/{workspaceSlug}/release-requests/{requestId}/submit`
- `POST /api/workspaces/{workspaceSlug}/release-requests/{requestId}/approve`
- `POST /api/workspaces/{workspaceSlug}/documents/{documentId}/publish`
- `POST /api/workspaces/{workspaceSlug}/documents/{documentId}/publish-version`

审批请求绑定申请时的文档版本。在线发布使用 `kind=live`，快照发布使用 `kind=snapshot`。发布请求体包含 `approval_id`。

## 操作审计

- `GET /api/workspaces/{workspaceSlug}/operations/audit-log`
- `GET /api/workspaces/{workspaceSlug}/operations/access-review`

两个接口都支持可选的 `limit` 查询参数，默认返回 50 条、最多返回 200 条操作事件。

## 交付回执与签名回调

- `POST /api/workspaces/{workspaceSlug}/delivery-receipts`
- `POST /api/workspaces/{workspaceSlug}/callbacks/deliveries`
- `POST /api/workspaces/{workspaceSlug}/callbacks/shipments`
- `GET /api/workspaces/{workspaceSlug}/callbacks/{eventId}`

回执请求包含 `document_id` 和 `reference`。回调使用 HMAC-SHA256 十六进制签名，回调事件保存接收状态、业务类型和引用，不保存签名原文。

## 文档自动化

- `POST /api/workspaces/{workspaceSlug}/documents/{documentId}/labels`

标签请求包含 `name`、`value` 和 `category`。自动化类别支持 `delivery` 与 `review`，成功响应返回持久化标签和处理任务 ID，制品通过任务与附件接口读取。

## 配额与预留

- `GET /api/workspaces/{workspaceSlug}/quotas`
- `POST /api/workspaces/{workspaceSlug}/quota-reservations`
- `POST /api/workspaces/{workspaceSlug}/quota-reservations/{reservationId}/confirm`
- `POST /api/workspaces/{workspaceSlug}/quota-authorizations`
- `POST /api/workspaces/{workspaceSlug}/quota-authorizations/{reservationId}/confirm`

预留请求包含 1–100 的 `amount`。配额视图返回 `limit`、`used`、`pending` 和 `remaining`。

## 实时事件

- `GET /api/workspaces/{workspaceSlug}/events`
- `GET /api/workspaces/{workspaceSlug}/events/review`

两个接口使用 `text/event-stream` 推送文档创建事件。访问复核流同时处理成员状态变化。

## 批量预览与暂存导入

- `POST /api/workspaces/{workspaceSlug}/exports/batch-preview`
- `POST /api/workspaces/{workspaceSlug}/exports/reviewed-batch`
- `POST /api/workspaces/{workspaceSlug}/imports/stage`
- `POST /api/workspaces/{workspaceSlug}/imports/{batchId}/links`
- `POST /api/workspaces/{workspaceSlug}/imports/{batchId}/finalize`
- `POST /api/workspaces/{workspaceSlug}/imports/{batchId}/finalize-version`

批量预览请求包含 1–20 个源任务条目。暂存导入使用与现有导入一致的 multipart `archive` 和 `import_kind=attachments`；链接请求包含 `entry` 和共享库 `target`。

## 协作与目录

- `POST /api/workspaces/{workspaceSlug}/documents/{documentId}/comments`
- `GET /api/workspaces/{workspaceSlug}/documents/{documentId}/comments`
- `POST /api/workspaces/{workspaceSlug}/comments/{commentId}/resolve`
- `POST /api/workspaces/{workspaceSlug}/documents/{documentId}/versions`
- `GET /api/workspaces/{workspaceSlug}/documents/{documentId}/versions`
- `GET /api/workspaces/{workspaceSlug}/documents/{documentId}/versions/{version}`
- `POST /api/workspaces/{workspaceSlug}/folders`
- `GET /api/workspaces/{workspaceSlug}/folders`

评论可关联同文档的开放父评论。版本快照保存当前数字版本、标题、正文和可见性；目录支持同工作区父子层级。

## 清单与用量

- `POST /api/workspaces/{workspaceSlug}/manifest-signatures`
- `POST /api/workspaces/{workspaceSlug}/manifest-verifications`
- `POST /api/workspaces/{workspaceSlug}/manifest-verifications/scoped`
- `GET /api/workspaces/{workspaceSlug}/manifest-verifications`
- `POST /api/workspaces/{workspaceSlug}/usage-reports`
- `POST /api/workspaces/{workspaceSlug}/usage-ingestions`
- `POST /api/workspaces/{workspaceSlug}/usage-ingestions/deduplicated`
- `GET /api/workspaces/{workspaceSlug}/usage-summary`

清单签名使用工作区默认密钥。用量摘要返回记录数、总用量和最近记录，去重接入按工作区报告 ID 拒绝重复。

## 网络与容量

- `GET /api/workspaces/{workspaceSlug}/network-summary`
- `GET /api/workspaces/{workspaceSlug}/reviewed-network-summary`
- `POST /api/workspaces/{workspaceSlug}/capacity-leases`
- `POST /api/workspaces/{workspaceSlug}/capacity-reservations`
- `GET /api/workspaces/{workspaceSlug}/capacity`

访问复核使用 `ATLAS_TRUSTED_PROXIES` 中的可信代理地址。容量摘要返回 `limit`、`active`、`max_active` 和 `completed`。
