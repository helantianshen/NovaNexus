# API Gateway

## 职责

- 系统唯一对外入口（端口 8080）
- JWT 认证与鉴权
- HTTP REST → Kitex RPC 请求转发
- WebSocket 连接管理（心跳、ACK、离线补推）
- 统一响应格式

## API 端点

### 公开端点（无需认证）

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/v1/users/register` | 用户注册 |
| POST | `/api/v1/users/login` | 用户登录，返回 Access Token + Refresh Token |
| POST | `/api/v1/users/refresh` | 刷新 Token（Refresh Token Rotation） |
| GET | `/ws?token={jwt}` | WebSocket 升级（token 通过 query param 传递） |
| GET | `/health` | 健康检查 |

### 需认证端点（Bearer JWT）

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/v1/users/:user_id` | 获取用户资料 |
| PUT | `/api/v1/users/profile` | 更新用户资料（user_id 从 JWT 提取，不可修改他人） |
| POST | `/api/v1/messages/send` | 发送消息 |
| GET | `/api/v1/messages/history` | 拉取消息历史（游标分页） |
| POST | `/api/v1/messages/mark_read` | 标记消息已读 |
| GET | `/api/v1/messages/unread` | 查询未读消息数 |

### 统一响应格式

```json
{
  "code": 0,
  "msg": "ok",
  "data": { ... }
}
```

HTTP 状态码统一返回 200，业务错误通过 body 中的 `code` 区分。这样避免了 RESTful 语义歧义（例如"参数错误"映射到 HTTP 400 在某些网关中会被截断）。

## 架构设计

### 分层结构

```
cmd/gateway/main.go                ← 入口：配置加载、依赖注入、启动
internal/gateway/
  handler/                          ← HTTP 处理器（请求绑定、参数校验、调用 RPC 客户端）
    user.go                         ← 用户相关端点
    message.go                      ← 消息相关端点（含离线队列逻辑）
    ws.go                           ← WebSocket 升级端点
  middleware/
    auth.go                         ← JWT Bearer Token 校验中间件
  rpc/                              ← Kitex RPC 客户端封装
    user.go                         ← User Service 客户端
    message.go                      ← Message Service 客户端
  ws/                               ← WebSocket 基础设施
    hub.go                          ← 连接池、心跳、ACK 处理、离线队列
```

### Gateway → 下游服务通信

Gateway 不直接访问数据库或 Redis（离线队列除外——见下文），所有业务数据通过 Kitex RPC 调用下游服务获取。当前使用直连模式（IP:Port），Phase 4 将切换为 etcd 服务发现。

### WebSocket 独立于 HTTP 中间件链

`/ws` 端点的认证不走 JWT 中间件，而是在 handler 内部从 query param 取 token 并手动校验。原因是 WebSocket 协议在浏览器端的 `new WebSocket()` 调用不支持自定义 HTTP Header，只能通过 URL query param 传 token。

## 面试考点

### 为什么 Gateway 直连 Redis（离线队列）而不通过 Message Service？

离线队列的操作是纯 KV 写入（LPUSH/LRANGE/DEL），不涉及业务逻辑。如果让 Message Service 管理离线队列，每条消息需要额外一次 RPC 调用去存取离线信息，增加链路延迟。Gateway 直连 Redis 做离线队列，本质上是把 Gateway 当作"接入层缓存"，这是一个常见的架构权衡——在不引入数据一致性问题的情况下减少一次网络跳转。

### WebSocket 心跳为什么是 30s ping + 60s pong 超时？

这是一个不对称设计：
- **30s ping 间隔**：足够频繁地检测死连接，又不会给移动端造成明显耗电
- **60s pong 超时**：给客户端 30s 的容错窗口——网络抖动时允许丢失一次 ping，第二次 ping 失败才断开

这两个值不是拍脑袋定的。如果 ping 太频繁（如 5s），移动端每 5s 唤醒一次网络模块，耗电显著；如果超时太短（如 pong 10s），弱网用户会频繁断开重连。

### 游标分页 vs 偏移分页

消息历史使用 `before_time` 毫秒时间戳作为游标分页，而不是 `page=1&size=20` 的偏移分页。原因：

1. **数据一致性**：翻页过程中有新消息插入时，偏移分页会导致同一条消息出现在第 2 页和第 3 页（"重复"或"遗漏"），游标分页以时间锚点为准，不受新消息影响
2. **性能**：`WHERE created_at < ? ORDER BY created_at DESC LIMIT 20` 走复合索引 `idx_to_chat_time`，偏移分页 `LIMIT 20 OFFSET 1000` 需要扫描 1020 行再丢弃 1000 行
