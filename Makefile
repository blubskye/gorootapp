.PHONY: proto

PROTO_OUT := internal/proto
PROTO_SRC := protos

proto:
	mkdir -p $(PROTO_OUT)
	protoc \
	  --proto_path=$(PROTO_SRC) \
	  --proto_path=/usr/include \
	  --go_out=$(PROTO_OUT) --go_opt=paths=source_relative \
	  --go-grpc_out=$(PROTO_OUT) --go-grpc_opt=paths=source_relative \
	  $(PROTO_SRC)/uuid.proto \
	  $(PROTO_SRC)/types.proto \
	  $(PROTO_SRC)/message.proto \
	  $(PROTO_SRC)/message_svc.proto \
	  $(PROTO_SRC)/channel.proto \
	  $(PROTO_SRC)/channelgroup.proto \
	  $(PROTO_SRC)/community.proto \
	  $(PROTO_SRC)/accessrule.proto \
	  $(PROTO_SRC)/file.proto \
	  $(PROTO_SRC)/webrtc.proto \
	  $(PROTO_SRC)/messaging.proto
