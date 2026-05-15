# Presence Service

## 职责

- 在线/离线状态管理（纯 Redis，无 MySQL）
- 单个/批量在线状态查询
- 最后在线时间记录
- 与 Gateway WebSocket Hub 联动（上线/下线自动更新）

## API（Thrift IDL）

| 方法 | 说明 |
|------|------|
| `Online` | 标记用户上线 |
| `Offline` | 标记用户下线 |
| `GetStatus` | 查询单个用户在线状态 + 最后在线时间 |
| `BatchGetStatus` | 批量查询（好友列表用） |

## 存储方案：Redis Bitmap + Hash

### 为什么用 Bitmap？

| 方案 | 存储 100 万用户状态 | 查询复杂度 | 内存占用 |
|------|-------------------|-----------|---------|
| Set（存在线用户 ID） | 取决于在线数 | O(1) | 8 字节 × 用户数 |
| Hash（存 userID→status） | 100 万字段 | O(1) | ~50MB |
| **Bitmap** | 1 bit × 用户数 | O(1) | ~125KB |

Bitmap 只需要 1 个 bit 表示一个用户的在线状态。100 万用户 ≈ 125KB 内存。Redis 的 `SETBIT` 和 `GETBIT` 复杂度都是 O(1)。

前提：userID 必须是连续的且较小（自增 ID 天然满足）。如果 ID 不连续（如 UUID），Bitmap 会有大量空洞浪费，此时 Set 更合适。这也是使用自增主键的隐性优势。

### Key 设计

```
online_users     → Bitmap: SETBIT/GETBIT userID 1/0
last_online      → Hash:   HSET/HGET userID timestamp(RFC3339)
```

### 批量查询用 Pipeline

`BatchIsOnline` 对每个 userID 创建 `GETBIT` 命令，用 Redis Pipeline 一次性发送，避免 N 次网络往返。100 个好友的在线状态查询只需 1 次网络 IO。

```go
pipe := r.rdb.Pipeline()
for _, id := range userIDs {
    cmds[i] = pipe.GetBit(ctx, onlineBitmapKey, id)
}
pipe.Exec(ctx) // 一次性发送所有命令
```

## Gateway 集成

### 上线/下线流程

```
Gateway Hub:
  Register(userID, conn)         ← 用户 WS 连接建立
    ├── conns[userID] = conn
    ├── presenceHandler(userID, true)   → Presence Service RPC: Online
    └── DrainOffline(userID)            → 补推离线消息

  Unregister(userID)              ← WS 断开/心跳超时
    ├── delete(conns, userID)
    └── presenceHandler(userID, false)  → Presence Service RPC: Offline
```

### 好友列表在线状态

Gateway GetFriends handler 的两阶段查询：

```
1. Friend Service RPC: GetFriends(userID) → 好友列表
2. Presence Service RPC: BatchGetStatus(friendIDs) → 在线状态 map
3. 合并: 遍历好友列表, friend.IsOnline = statuses[friend.UserID]
```

这是一种常见的 API 组合模式——Gateway 作为编排层，组合多个下游服务的数据，对客户端透明。

## 面试考点

### Bitmap vs Set 的选择条件？

Bitmap 优势在于极致的空间效率（1 bit/user），但有两个条件：
1. userID 必须连续且密集——自增主键天然满足
2. 用户总数不能太大——Bit 偏移量是 32 位有符号整数（最大 ~21 亿），对大部分应用足够

适合场景：IM 在线状态、签到打卡、用户标签。

不适合场景：稀疏 ID（如 UUID）、超过 21 亿用户、需要按状态值排序。

### Pipeline 和 Transaction 的区别？

- **Pipeline**：批量发送命令，不保证原子性，适合批量读（如批量查在线状态）
- **Transaction (MULTI/EXEC)**：原子性执行，适合批量写（如创建群时的多个 INSERT）

在线状态查询不需要原子性——查 100 个好友过程中有一个好友刚好上线/下线，延迟看到一两秒是可以接受的。

### 为什么不在 Gateway 直接操作 Redis 而是通过 Presence Service RPC？

Gateway 已经直连 Redis 做离线队列了（LPUSH/LRANGE），为什么不在 Gateway 直接 SETBIT/GETBIT 管理在线状态？

答案是**数据归属**——离线队列是纯接入层缓存，而在线状态是业务数据（最后在线时间要被其他服务查询）。如果 Presence Service 是一个独立的服务，它可以被 Friend Service、Message Service、Group Service 任何一方调用。Phase 4 还会加上"状态变更 → RabbitMQ → 通知好友"的事件驱动逻辑，放在 Presence Service 里自然聚合。
