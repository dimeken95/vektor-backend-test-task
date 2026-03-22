.PHONY: proto build test run docker-build docker-up

PROTOC_GEN_GO ?= $(shell go env GOPATH)/bin/protoc-gen-go
PROTOC_GEN_GO_GRPC ?= $(shell go env GOPATH)/bin/protoc-gen-go-grpc

proto:
	@mkdir -p api/shipment/v1
	protoc -I proto \
		--go_out=api --go_opt=module=vektor-test-task/api \
		--go-grpc_out=api --go-grpc_opt=module=vektor-test-task/api \
		proto/shipment/v1/shipment.proto

# If include path for well-known types fails on your machine, install googleapis or use:
# protoc -I proto -I third_party/googleapis ...

build:
	go build -o bin/server ./cmd/server

test:
	go test ./...

run:
	go run ./cmd/server

docker-build:
	docker compose build

docker-up:
	docker compose up --build
