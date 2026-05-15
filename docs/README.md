# NovaNexus — IM 即时通讯微服务项目

## 项目概述

基于 CloudWeGo 生态（Hertz + Kitex + Sonic）构建的即时通讯服务平台，7 个微服务，Go 1.26。

## 技术栈

| 类别 | 选型 | 理由 |
|------|------|------|
| HTTP 框架 | Hertz (CloudWeGo) | 高性能、字节生产验证、Go 原生 |
| RPC 框架 | Kitex (CloudWeGo) | Thrift IDL、服务注册/发现、内置熔断 |
| 序列化 | Sonic (CloudWeGo) | SIMD 加速 JSON，比标准库快 3-5 倍 |
| 数据库 | MySQL 8.0 + sqlx | 手写 SQL 保有掌控力，面试能讲清执行计划 |
| 缓存 | Redis 7.x | ZSET 热消息缓存 + List 离线队列 |
| 消息队列 | RabbitMQ 3.x | AMQP 标准协议，面试高频 |
| 服务注册 | etcd | Go 原生，K8s 底层标准 |
| 配置管理 | Viper + YAML | 本地轻量，生产可切换 etcd Watch |
| WebSocket | hertz-contrib/websocket | CloudWeGo 官方插件，sonic 序列化 |
| 容器化 | Docker Compose | 一键启动 MySQL + Redis + RabbitMQ + etcd |

## 架构图

```
                    ┌─────────────────────────────────┐
                    │     API Gateway :8080 (Hertz)     │
                    │   HTTP REST + WebSocket /ws        │
                    └──────┬──────────┬───────┬─────────┘
                           │          │       │
              ┌────────────┼──────────┼───────┼────────────┐
              │            │          │       │            │
              ▼            ▼          ▼       ▼            ▼
        ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐
        │  User   │ │ Friend  │ │ Message │ │  Group  │ │Presence │
        │ :8881   │ │ :8883   │ │ :8882   │ │ :8884   │ │ :8886   │
        └─────────┘ └─────────┘ └────┬────┘ └─────────┘ └─────────┘
                                     │
                                     ▼
                              ┌──────────────┐
                              │  Push Service │
                              │    :8885      │
                              └──────────────┘

基础设施: MySQL :13306 | Redis :6379 | RabbitMQ :5672 | etcd :2379
```

## 当前进度

| Phase | 状态 | 内容 |
|-------|------|------|
| Phase 1 | ✅ 完成 | 用户注册/登录、JWT 双 Token、Gateway 路由转发 |
| Phase 2 | ✅ 完成 | 消息发送/历史、WebSocket 实时推送、已读/未读、Redis 缓存、离线补推 |
| Phase 3 | ✅ 完成 | 好友管理、群组、在线状态 |
| Phase 3.1 | ✅ 完成 | 好友申请/处理/列表/备注、黑名单、跨表补全用户信息 |
| Phase 3.2 | ✅ 完成 | 群创建/解散、成员管理、角色权限、公告、跨表补全 |
| Phase 3.3 | ✅ 完成 | Redis Bitmap 在线状态、Pipeline 批量查询、WS 上下线联动 |
| Phase 4 | ⏳ 待开始 | etcd 服务发现、OTEL 链路追踪、Wire DI、限流熔断、测试、K8s |

## 各服务文档

- [API Gateway](./gateway.md) — 统一入口、JWT 鉴权、WebSocket 管理
- [User Service](./user-service.md) — 注册登录、Token 管理
- [Message Service](./message-service.md) — 消息收发、历史分页、Redis 缓存
- [Friend Service](./friend-service.md) — 好友申请、关系管理、黑名单
- [Group Service](./group-service.md) — 群创建/解散、角色权限、成员管理
- [Presence Service](./presence-service.md) — Redis Bitmap 在线状态、WS 上下线联动
- [WebSocket 实时推送](./websocket.md) — 连接管理、心跳保活、离线补推

## 数据流示例

```
Alice 发消息 "Hello" 给 Bobby:

1. Alice → POST /messages/send → Gateway → Message Service → MySQL INSERT
2. Message Service → Redis ZADD 热缓存
3. Gateway → hub.SendToUser(Bobby, payload)
   ├─ 在线 → WebSocket 实时推送 → Bobby 立刻看到
   └─ 不在线 → Redis List 暂存 → Bobby 上线后自动补推
4. Bobby 客户端收到消息 → 渲染 → 发 ACK
5. Gateway 收到 ACK → Message Service → UPDATE status=read
```

## 快速启动

```bash
# 1. 启动基础设施
make infra-up

# 2. 启动服务（三个终端）
go run ./cmd/user
go run ./cmd/message
go run ./cmd/gateway

# 3. 测试
curl -X POST http://localhost:8080/api/v1/users/register \
  -H "Content-Type: application/json" \
  -d '{"username":"alice","password":"123456","nickname":"Alice"}'
```
