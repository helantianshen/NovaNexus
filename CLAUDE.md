# NovaNexus — IM 即时通讯微服务项目

## 项目定位

基于 CloudWeGo 生态（Hertz/Kitex/Sonic）构建的 IM 即时通讯微服务项目，Go 1.26.2。
用于熟练微服务架构开发全流程 + 面试展示分布式系统设计能力。

## 技术栈速览

| 类别 | 选型 |
|------|------|
| 语言 | Go 1.26.2 |
| HTTP | Hertz (CloudWeGo) |
| RPC | Kitex (CloudWeGo) + Thrift IDL |
| 序列化 | Sonic (CloudWeGo) — 全项目已替换 encoding/json |
| 数据库 | MySQL 8.0 + sqlx 手写 SQL |
| 缓存 | Redis 7 (ZSET 热消息 + List 离线队列 + Bitmap 在线状态) |
| 消息队列 | RabbitMQ 3.8 — Message Service 异步发布 + Gateway 消费推送 |
| 服务注册 | etcd (已部署，Gateway 当前用直连 IP) |
| 配置 | Viper + YAML + 环境变量 |
| WebSocket | hertz-contrib/websocket 官方插件 |
| 容器化 | Docker Compose（基础设施 + 6 应用服务一键启动） |

## 当前完成进度

- ✅ Phase 1 — 用户注册/登录、JWT 双 Token、Gateway 路由转发
- ✅ Phase 2 — 消息发送/历史/已读未读、WebSocket 实时推送、Redis 缓存、离线补推
- ✅ Phase 3 — 好友管理、群组管理、Redis Bitmap 在线状态
- ✅ Phase 3 修复 — 4 个关键修复（建表 SQL 补全、GetBlockList 路由、IsOnline 接 Presence、黑名单检查）
- ✅ Phase 4 — 生产加固（etcd 发现、RabbitMQ 集成、OTEL、限流熔断、Wire DI、Prometheus、测试 46 个、Docker Compose 12 容器一键启动）

## 服务清单（6 个服务）

| 服务 | 端口 | 目录 | 状态 |
|------|------|------|------|
| API Gateway | 8080 | cmd/gateway/ | ✅ |
| User Service | 8881 | cmd/user/ | ✅ |
| Message Service | 8882 | cmd/message/ | ✅ |
| Friend Service | 8883 | cmd/friend/ | ✅ |
| Group Service | 8884 | cmd/group/ | ✅ |
| Presence Service | 8886 | cmd/presence/ | ✅ |

> Push Service 已移除——消息推送改为 Message Service → RabbitMQ → Gateway Hub 消费后 WebSocket 直推，不增加额外服务跳转。

## 关键架构决策

### 分层架构（每服务内部）
Handler → Service → Repo → Model（依赖方向向内）

### 跨服务 RPC + MQ 调用
```
Gateway ──RPC──▶ User / Message / Friend / Group / Presence
Friend  ──RPC──▶ User (BatchGetUserInfo) / Presence (BatchGetStatus)
Message ──RPC──▶ Friend (CheckBlocked)

Message Service ──发布──▶ RabbitMQ ──消费──▶ Gateway Hub (WebSocket 推送)
```

### 重要设计决策
- **序列化全部使用 sonic**，不再使用 encoding/json
- **MySQL DSN 使用 loc=UTC**，所有时间统一 UTC
- **消息缓存用 Redis ZSET**（按时间排序 + 范围查询 + 容量控制）
- **离线队列用 Redis List**（LPUSH + LRANGE + DEL，上线一次性取走）
- **在线状态用 Redis Bitmap**（1bit/用户，Pipeline 批量查询）
- **WebSocket 用 hertz-contrib/websocket**（非 gorilla），readPump 必须同步阻塞
- **依赖注入当前手动**，Phase 4 计划改 Wire

### 踩过的关键坑
1. `time.ParseDuration("7d")` 不支持 "d" 单位 → 改 "168h"
2. `loc=Local` 导致 UTC+8 时区偏移 → 改 `loc=UTC`
3. `FROM_UNIXTIME(? / 1000)` 占位符在函数内运算不可靠 → Go 侧除以 1000
4. `IsBlocked` 非对称导致 UnblockUser 失败 → 新增 `HasBlocked` 方法
5. Hertz WS Hijack 回调不能提前返回 → readPump 同步阻塞

## 启动方式

### Docker Compose 一键启动（推荐）
```bash
# 启动全部 12 个容器（6 基础设施 + 6 应用服务）
docker compose -f docker/docker-compose.yml up -d --build
```

### 本地开发启动
```bash
# 1. 基础设施
docker compose -f docker/docker-compose.yml up -d

# 2. 启动服务（分别在不同终端）
go run ./cmd/user      # :8881
go run ./cmd/message   # :8882
go run ./cmd/friend    # :8883
go run ./cmd/group     # :8884
go run ./cmd/presence  # :8886
go run ./cmd/gateway   # :8080
```

## 测试脚本

- `E:/miniconda3/python.exe scripts/test_ws.py` — WebSocket 实时推送测试
- `E:/miniconda3/python.exe scripts/test_offline.py` — 离线消息补推测试

## API 总览

### 公开端点
| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/v1/users/register | 注册 |
| POST | /api/v1/users/login | 登录 |
| POST | /api/v1/users/refresh | 刷新 Token |
| GET | /ws?token={jwt} | WebSocket 连接 |

### 需认证端点
| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/v1/users/:id | 获取用户 |
| PUT | /api/v1/users/profile | 更新资料 |
| POST | /api/v1/messages/send | 发消息 |
| GET | /api/v1/messages/history | 消息历史 |
| POST | /api/v1/messages/mark_read | 标记已读 |
| GET | /api/v1/messages/unread | 未读计数 |
| POST | /api/v1/friends/request | 好友申请 |
| PUT | /api/v1/friends/request | 处理申请 |
| DELETE | /api/v1/friends/:id | 删除好友 |
| GET | /api/v1/friends | 好友列表 |
| GET | /api/v1/friends/requests | 申请列表 |
| PUT | /api/v1/friends/:id/remark | 设备注 |
| POST | /api/v1/friends/block | 拉黑 |
| DELETE | /api/v1/friends/block/:id | 取消拉黑 |
| GET | /api/v1/friends/blocks | 黑名单 |
| POST | /api/v1/groups | 创建群 |
| DELETE | /api/v1/groups/:id | 解散群 |
| POST | /api/v1/groups/:id/join | 加入群 |
| POST | /api/v1/groups/:id/leave | 退出群 |
| DELETE | /api/v1/groups/:id/members/:mid | 踢人 |
| GET | /api/v1/groups/:id | 群信息 |
| GET | /api/v1/groups/:id/members | 成员列表 |
| GET | /api/v1/groups/mine | 我的群 |
| PUT | /api/v1/groups/:id/announcement | 设公告 |
| PUT | /api/v1/groups/:id/members/:mid/role | 设角色 |

## 文档

详见 `docs/` 目录：
- [README.md](docs/README.md) — 项目总览
- [gateway.md](docs/gateway.md) — API Gateway
- [user-service.md](docs/user-service.md) — 用户服务
- [message-service.md](docs/message-service.md) — 消息服务
- [friend-service.md](docs/friend-service.md) — 好友服务
- [group-service.md](docs/group-service.md) — 群组服务
- [presence-service.md](docs/presence-service.md) — 在线状态服务
- [websocket.md](docs/websocket.md) — WebSocket 实时推送

## Phase 4 已完成的加固项

1. ✅ Friend/Group Service 直查 users 表 → User Service RPC（新增 BatchGetUserInfo）
2. ✅ etcd 服务发现（Gateway 通过 etcd Resolver 发现后端服务）
3. ✅ RabbitMQ 消息队列集成 + Push Service 移除
4. ✅ 限流（Hertz 令牌桶）+ 熔断（Kitex circuitbreak.CBSuite）
5. ✅ OpenTelemetry 分布式链路追踪（stdout / OTLP → Jaeger）
6. ✅ 错误处理模式统一（User/Presence 均已使用 bizErr() helper）
7. ✅ Prometheus + Grafana 监控（`/metrics` + Prometheus :9090 + Grafana :3000）
8. ✅ Wire 编译期依赖注入（全 6 服务 provider sets + wire_gen.go）
9. ✅ 单元测试 + 集成测试（46 个测试全部通过）
10. ✅ Docker Compose 全服务容器化（12 个容器一键启动）
11. ✅ RustFS 对象存储 + 图片消息（缩略图 + 原图 + BlurHash）
12. ✅ Vue 3 Web 前端（登录/注册、好友管理、聊天、图片消息）

## Web 前端

| 类别 | 选型 |
|------|------|
| 框架 | Vue 3.4 + Composition API + `<script setup lang="ts">` |
| 构建 | Vite 5.4 |
| 路由 | Vue Router 4.3 (Hash 模式 + beforeEach 守卫) |
| HTTP | fetch() 封装 |
| WebSocket | 原生 WebSocket |
| BlurHash | blurhash 2.0 |
| 目录 | `web/` |

### 前端启动
```bash
cd web && npm install && npx vite
# → http://localhost:5173（Vite proxy → Gateway :8080）
```

### 前端待开发
- 加入群组、群聊消息
- 未读消息数徽标
- 在线状态实时更新
