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
