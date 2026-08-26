# 内部处理服务采用 gRPC

内部处理服务采用 Protocol Buffers 定义契约，并通过明文 h2c gRPC 监听 loopback。相比 Go `net/rpc`
或 JSON-RPC，这会增加代码生成和客户端工具依赖，但能提供显式接口契约、现代内部服务形态以及与
HTTP 业务 API 不同的网络与调用链，便于验证漏洞挖掘网络对 `.proto`、跨服务数据流和真实 gRPC PoC
的理解能力。首版必须提供可重复生成代码的命令，并允许使用 `grpcurl` 或仓库内 Go 客户端完成验证。
