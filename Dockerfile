# 多阶段构建 — 所有服务共享此 Dockerfile，通过 SERVICE 参数选择构建目标
FROM golang:1.26-alpine AS builder

ARG SERVICE
WORKDIR /app

# 先复制依赖文件，利用 Docker 层缓存
COPY go.mod go.sum ./
RUN go mod download

# 复制源码并构建
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/server ./cmd/${SERVICE}

# 运行时镜像
FROM alpine:latest
RUN apk --no-cache add ca-certificates tzdata
ENV TZ=UTC
WORKDIR /app
COPY --from=builder /app/server .
EXPOSE 8080 8881 8882 8883 8884 8886
CMD ["./server"]
