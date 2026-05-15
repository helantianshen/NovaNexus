.PHONY: all build run clean test lint help \
        infra-up infra-down \
        gen-user gen-message gen-friend gen-group gen-presence gen-all \
        run-gateway run-user run-message run-friend run-group run-presence

# ============================================================
# Variables
# ============================================================
GOPATH ?= $(shell go env GOPATH)
GOBIN  ?= $(GOPATH)/bin
KITEX  := $(GOBIN)/kitex

# Service ports
PORT_GATEWAY  ?= 8080
PORT_USER     ?= 8881
PORT_MESSAGE  ?= 8882
PORT_FRIEND   ?= 8883
PORT_GROUP    ?= 8884
PORT_PRESENCE ?= 8886

# ============================================================
# All
# ============================================================
all: build

build: gen-all
	@echo "Building all services..."
	@go build -o bin/gateway  ./cmd/gateway
	@go build -o bin/user     ./cmd/user
	@go build -o bin/message  ./cmd/message
	@go build -o bin/friend   ./cmd/friend
	@go build -o bin/group    ./cmd/group
	@go build -o bin/presence ./cmd/presence

run: build
	@echo "Starting all services..."
	@./bin/user &
	@./bin/message &
	@./bin/friend &
	@./bin/group &
	@./bin/presence &
	@sleep 2
	@./bin/gateway

test:
	@go test -v -race ./...

lint:
	@golangci-lint run ./...

clean:
	@rm -rf bin/

# ============================================================
# Infrastructure (Docker Compose)
# ============================================================
infra-up:
	@docker compose -f docker/docker-compose.yml up -d
	@echo "Infrastructure started (MySQL, Redis, RabbitMQ, etcd)"

infra-down:
	@docker compose -f docker/docker-compose.yml down
	@echo "Infrastructure stopped"

# ============================================================
# Code Generation (Kitex + Thrift)
# ============================================================
gen-user:
	@echo "Generating user service..."
	@$(KITEX) -module github.com/novanexus/novanexus -service user api/user/user.thrift

gen-message:
	@echo "Generating message service..."
	@$(KITEX) -module github.com/novanexus/novanexus -service message api/message/message.thrift

gen-friend:
	@echo "Generating friend service..."
	@$(KITEX) -module github.com/novanexus/novanexus -service friend api/friend/friend.thrift

gen-group:
	@echo "Generating group service..."
	@$(KITEX) -module github.com/novanexus/novanexus -service group api/group/group.thrift

gen-presence:
	@echo "Generating presence service..."
	@$(KITEX) -module github.com/novanexus/novanexus -service presence api/presence/presence.thrift

gen-all: gen-user gen-message gen-friend gen-group gen-presence

# ============================================================
# Run individual services (development)
# ============================================================
run-gateway:
	@go run ./cmd/gateway

run-user:
	@go run ./cmd/user

run-message:
	@go run ./cmd/message

run-friend:
	@go run ./cmd/friend

run-group:
	@go run ./cmd/group

run-presence:
	@go run ./cmd/presence
