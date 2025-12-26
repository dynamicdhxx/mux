PROTO_SRC=api/proto/workflow.proto
PROTO_OUT=api/proto

fmt:
	gofmt -w .

tidy:
	go mod tidy

proto:
	protoc --go_out=. --go-grpc_out=. $(PROTO_SRC)

.PHONY: fmt tidy proto


