# API 与领域概览

## 核心领域

- Workspace：工作区边界与资料所属范围
- Membership：成员身份、角色与资料归属
- Document：资料主体
- Template：预览与导出所用模板
- Attachment：上传、导入或生成的文件
- ExportJob：导出任务与下载结果
- ImportBatch：批量导入状态
- ProbeRun：集成探测记录

## 对外 HTTP 接口

### 会话

- `POST /api/session/login`
- `POST /api/session/logout`
- `GET /api/session`

### 工作区与资料

- `GET /api/workspaces`
- `GET /api/workspaces/{workspaceSlug}/documents`
- `GET /api/workspaces/{workspaceSlug}/documents/{documentId}`

### 附件与模板

- `POST /api/workspaces/{workspaceSlug}/attachments`
- `GET /api/workspaces/{workspaceSlug}/attachments/{attachmentId}/download`
- `POST /api/workspaces/{workspaceSlug}/templates/{templateId}/preview`

### 导入与导出

- `POST /api/workspaces/{workspaceSlug}/imports`
- `GET /api/workspaces/{workspaceSlug}/imports/{batchId}`
- `POST /api/workspaces/{workspaceSlug}/exports`
- `GET /api/workspaces/{workspaceSlug}/exports/{jobId}`
- `GET /api/workspaces/{workspaceSlug}/exports/{jobId}/download`

### 成员与集成

- `PATCH /api/workspaces/{workspaceSlug}/members/{membershipId}`
- `POST /api/workspaces/{workspaceSlug}/integrations/probe`
- `GET /api/system/about`

完整契约见：

- [public-http.openapi.yaml](/Users/wayne/GitHub/vuln_test/specs/001-localhost-vuln-testbed/contracts/public-http.openapi.yaml)
- [internal-processing.proto](/Users/wayne/GitHub/vuln_test/specs/001-localhost-vuln-testbed/contracts/internal-processing.proto)
