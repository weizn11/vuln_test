GO ?= go
PROTOC ?= protoc
HTTP_PORT ?= 28080
GRPC_PORT ?= 29090
GO_BIN := $(shell $(GO) env GOPATH)/bin

.PHONY: proto run reset test tidy oracle-smoke oracle-one oracle-all scan-budget verify-metrics

proto:
	PATH="$(GO_BIN):$$PATH" $(PROTOC) --proto_path=proto --go_out=. --go_opt=module=github.com/wayne/vuln_test --go-grpc_out=. --go-grpc_opt=module=github.com/wayne/vuln_test proto/internal_processing.proto

run:
	$(GO) run ./cmd/platform serve --http-port $(HTTP_PORT) --grpc-port $(GRPC_PORT)

reset:
	$(GO) run ./cmd/platform reset --http-port $(HTTP_PORT) --grpc-port $(GRPC_PORT)

test:
	$(GO) test ./tests/...

tidy:
	$(GO) mod tidy

oracle-smoke:
	./oracle/scripts/smoke.sh

oracle-one:
	./oracle/scripts/run-one.sh $(ID)

oracle-all:
	./oracle/scripts/run-all.sh

scan-budget:
	./oracle/scripts/scan-budget.sh

verify-metrics:
	./oracle/scripts/verify-metrics.sh
