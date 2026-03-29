.PHONY: proto clean

PROTO_OUT := internal/proto
PROTO_SRC := protos
PROTO_FILES := $(wildcard $(PROTO_SRC)/*.proto)

proto:
	mkdir -p $(PROTO_OUT)
	protoc \
	  --proto_path=$(PROTO_SRC) \
	  --go_out=$(PROTO_OUT) --go_opt=paths=source_relative \
	  --go-grpc_out=$(PROTO_OUT) --go-grpc_opt=paths=source_relative \
	  $(PROTO_FILES)

clean:
	rm -f $(PROTO_OUT)/*.go
