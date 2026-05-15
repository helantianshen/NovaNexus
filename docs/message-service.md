# Message Service

## 职责

- 消息发送与持久化
- 消息历史查询（游标分页）
- 消息状态管理（已发送 → 已送达 → 已读）
- 未读计数
- Redis 热消息缓存

## API（Thrift IDL）

| 方法 | 说明 |
|------|------|
| `SendMessage` | 发送一条消息，返回 msg_id 和创建时间 |
| `GetHistory` | 游标分页拉取会话消息历史 |
| `MarkRead` | 将一批消息标记为"已读" |
| `GetUnreadCount` | 查询某个会话中发给当前用户的未读消息数 |

## 分层架构

```
internal/message/
  handler/handler.go    ← Kitex RPC 实现
  service/message.go    ← 业务逻辑（缓存优先读、游标分页、状态流转）
  repo/
    message.go          ← MySQL 数据访问（sqlx）
    cache.go            ← Redis 缓存访问（ZSET 热消息）
  model/message.go      ← Message 实体 + 常量定义
```

## 数据库设计

### messages 表

| 字段 | 类型 | 说明 | 设计考量 |
|------|------|------|---------|
| id | BIGINT | 自增主键 | — |
| from_id | BIGINT | 发送者 ID | 索引 `idx_from_id` |
| to_id | BIGINT | 接收者 ID（用户或群） | 与 chat_type 组成复合索引 |
| chat_type | TINYINT | 1=单聊 2=群聊 | 复合索引 `idx_to_chat_time(to_id, chat_type, created_at)` |
| content_type | TINYINT | 1=text 2=image 3=file 4=voice | 预留扩展 |
| content | TEXT | 消息内容 | TEXT 可存 64KB，够用文本消息 |
| status | TINYINT | 1=sent 2=delivered 3=read | TINYINT 而非 ENUM，扩展零成本 |
| created_at | DATETIME | 创建时间（UTC） | 复合索引中的排序字段 |

### 为什么复合索引是 `(to_id, chat_type, created_at)`？

消息历史查询的核心 SQL：

```sql
SELECT * FROM messages
WHERE to_id = ? AND chat_type = ?
  AND created_at <= FROM_UNIXTIME(?)
ORDER BY created_at DESC
LIMIT 20
```

这个查询的 WHERE 条件正好命中索引最左前缀 + 范围扫描：
1. `to_id = ?` → 索引第一列，精准定位
2. `chat_type = ?` → 索引第二列，进一步过滤
3. `created_at <= ?` → 索引第三列，范围扫描，且天然支持 ORDER BY DESC

不需要额外的排序操作（Using filesort）。

## Redis 缓存设计

### 数据结构选型：为什么用 ZSET（有序集合）？

Redis 有五种核心数据结构，选 ZSET 的原因：

| 数据结构 | 能按时间排序？ | 能范围查询？ | 能设上限？ | 适合？ |
|---------|:---:|:---:|:---:|:---:|
| String | ✗ | ✗ | ✗ | ✗ |
| Hash | ✗ | ✗ | ✗ | ✗ |
| List | ✓（插入序） | ✗（只能头尾） | ✓（LTRIM） | ✗ |
| Set | ✗ | ✗ | ✗ | ✗ |
| **ZSET** | ✓（score） | ✓（ZRANGEBYSCORE） | ✓（ZREMRANGEBYRANK） | ✅ |

消息需要满足三个条件：
1. **按时间排序**：ZSET 的 score 存 created_at 秒数，天然有序
2. **范围查询**：`ZREVRANGEBYSCORE` 按 score 倒序翻页，支持游标分页
3. **容量控制**：`ZREMRANGEBYRANK` 只保留最新 100 条，防止内存膨胀

List 只能按插入顺序（不能按消息时间排序），Set 无序且无范围查询，Hash 的 field 排序需要客户端做。ZSET 是最优解。

### 缓存 Key 设计

```
格式: chat:{chat_type}:{min_user_id}:{max_user_id}
示例: chat:1:1:2   （Alice=1 和 Bobby=2 的单聊会话）
```

单聊场景下，Alice→Bobby 和 Bobby→Alice 的消息存在同一个 key 里。实现方式：用户 ID 排序，小的在前面——保证无论谁发谁收，都命中同一个缓存。

### 缓存读取策略（Cache-Aside 变体）

```
查历史:
  1. Redis ZREVRANGEBYSCORE → 命中 → 直接返回
  2. 未命中 → MySQL 查询 → 返回（当前不回填缓存）
 
写消息:
  1. MySQL INSERT（主持久化）
  2. Redis ZADD（热缓存，忽略错误）
  3. Redis ZREMRANGEBYRANK（保留最新 100 条）
```

为什么写入时同步更新缓存而非查询时回填？消息写入频率远低于查询频率，写入时顺带更新缓存的代价可忽略，且避免了缓存回填的延迟和一致性问题。

### 为什么用 sonic 而不是 encoding/json？

`sonic` 是字节跳动开源的高性能 JSON 库，利用 SIMD 指令和 JIT 编译加速序列化，比标准库快 3-5 倍。WebSocket 消息推送和 Redis 缓存读写都是高频序列化场景，使用 sonic 是 CloudWeGo 生态的默认选择。

## 消息状态流转

```
sent(1) ──WebSocket 推送成功──▶ delivered(2) ──客户端 ACK──▶ read(3)
```

| 状态 | 含义 | 触发时机 |
|------|------|---------|
| sent (1) | 已发送 | 消息写入 MySQL |
| delivered (2) | 已送达 | WebSocket 推送成功（接收者已在线收到） |
| read (3) | 已读 | 客户端发回 ACK |

## 踩坑记录

| 问题 | 原因 | 修复 |
|------|------|------|
| 历史查询始终为空 | `FROM_UNIXTIME(? / 1000)` — SQL 占位符在函数内做除法行为不可靠 | Go 侧除以 1000 转秒数，SQL 写 `FROM_UNIXTIME(?)` |
| `created_at <= beforeTime` 仍为空 | 秒级精度下，消息创建时间和查询时间落在同一秒，`<=` 比较失败 | 加 5 秒缓冲 `beforeTime + 5000` |
| 缓存写入后查不到 | `time.Now()` 返回本地时间（UTC+8），MySQL 运行在 UTC | DSN 改为 `loc=UTC`，`time.Now().UTC()` 统一时区 |

## 面试考点

### ZSET 的底层实现是什么？

Redis ZSET 在元素较少时使用 **ziplist**（压缩列表），元素多时切换为 **skiplist（跳表）+ dict（字典）** 组合：
- 跳表负责按 score 排序和范围查询（O(log N)）
- 字典负责按 member 精确查找（O(1)）

面试官可能会追问"为什么用跳表而不是红黑树/B+树？"——跳表的实现比平衡树简单、支持范围查询、并发场景下加锁粒度更细。

### ZREVRANGEBYSCORE 的时间复杂度是多少？

O(log N + M)，N 是 ZSET 总元素数，M 是返回的元素数。log N 来自跳表的二分查找定位到 score 起点，M 来自遍历返回结果。

### 缓存穿透/击穿/雪崩的应对？

- **穿透**（查不存在的数据）：ZSET 的 member 存 JSON，即使数据不存在也不会有空缓存问题
- **击穿**（热点 key 过期）：ZSET 没有整体过期时间，只通过 ZREMRANGEBYRANK 控制容量
- **雪崩**（大量 key 同时过期）：每个会话独立 key，不会同时过期
