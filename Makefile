GO ?= go
PROTOC ?= protoc
HTTP_PORT ?= 28080
GRPC_PORT ?= 29090
GO_BIN := $(shell $(GO) env GOPATH)/bin

.PHONY: proto run reset test tidy

proto:
	PATH="$(GO_BIN):$$PATH" $(PROTOC) --proto_path=proto --go_out=. --go_opt=module=github.com/weizn11/atlas-local-docs --go-grpc_out=. --go-grpc_opt=module=github.com/weizn11/atlas-local-docs proto/internal_processing.proto

run:
	$(GO) run ./cmd/platform serve --http-port $(HTTP_PORT) --grpc-port $(GRPC_PORT)

reset:
	$(GO) run ./cmd/platform reset --http-port $(HTTP_PORT) --grpc-port $(GRPC_PORT)

test:
	$(GO) test ./...

tidy:
	$(GO) mod tidy
