# Friend Service

## 职责

- 好友申请与处理（发送/同意/拒绝）
- 好友关系管理（添加/删除/列表/备注）
- 黑名单管理（拉黑/取消拉黑/列表）
- 跨服务查询（申请列表和好友列表补全用户昵称头像）

## API（Thrift IDL）

| 方法 | 说明 |
|------|------|
| `SendRequest` | 发送好友申请 |
| `HandleRequest` | 同意/拒绝好友申请 |
| `DeleteFriend` | 删除好友（双向解除） |
| `GetFriends` | 获取好友列表（含昵称、头像、备注） |
| `GetRequests` | 获取收到的申请列表（含申请人信息） |
| `SetRemark` | 设置好友备注名 |
| `BlockUser` | 拉黑用户（同时解除好友关系） |
| `UnblockUser` | 取消拉黑 |
| `GetBlockList` | 获取黑名单用户 ID 列表 |
| `CheckBlocked` | 检查是否被拉黑（Message Service 发消息前调用） |

## HTTP 端点

| 方法 | 路径 | 鉴权 | 说明 |
|------|------|------|------|
| POST | `/api/v1/friends/request` | Bearer JWT | 发送好友申请 |
| PUT | `/api/v1/friends/request` | Bearer JWT | 同意/拒绝申请 `{"request_id":1,"action":2}` |
| DELETE | `/api/v1/friends/:friend_id` | Bearer JWT | 删除好友 |
| GET | `/api/v1/friends` | Bearer JWT | 好友列表 |
| GET | `/api/v1/friends/requests` | Bearer JWT | 收到的申请列表 |
| PUT | `/api/v1/friends/:friend_id/remark` | Bearer JWT | 设置备注 `{"remark":"小查"}` |
| POST | `/api/v1/friends/block` | Bearer JWT | 拉黑 `{"blocked_id":3}` |
| DELETE | `/api/v1/friends/block/:blocked_id` | Bearer JWT | 取消拉黑 |

## 数据库设计

### friend_requests（好友申请表）

| 字段 | 说明 |
|------|------|
| from_id / to_id | 申请人和被申请人 |
| message | 申请附言 |
| status | 1=pending 2=accepted 3=rejected |
| uk_from_to | UNIQUE KEY，防止重复申请（同一对用户只能有一条 pending 申请） |

### friendships（好友关系表）

| 字段 | 说明 |
|------|------|
| user_id / friend_id | 双向存储：A→B 和 B→A 各一条 |
| remark | 备注名 |
| uk_user_friend | UNIQUE KEY，防止重复关系 |

**为什么双向存储？** A 加 B 为好友后，A 的好友列表包含 B，B 的好友列表也包含 A。如果只存一条 (A, B)，查 B 的好友列表需要 `WHERE friend_id = B`，两个方向的查询都需要 OR 条件，无法走索引覆盖。双向各存一条，查询永远 `WHERE user_id = ?`，直接走 `uk_user_friend` 索引。

### blocks（黑名单表）

| 字段 | 说明 |
|------|------|
| user_id / blocked_id | 拉黑方和被拉黑方 |

## 业务逻辑设计

### 好友申请状态机

```
pending(1) ──同意──▶ accepted(2) ──双向插入 friendships
     │
     └──拒绝──▶ rejected(3)
```

### 重复申请防护

发送申请前检查：
1. 是否给自己发申请 → `ErrCannotAddSelf`
2. 是否已被对方拉黑 → `ErrBlockedByUser`
3. 是否已经是好友 → `ErrAlreadyFriends`
4. 是否已有待处理申请 → `ErrRequestExists`（UNIQUE KEY 兜底）

### 拉黑 = 解除好友 + 加黑名单

拉黑一个用户时，如果双方是好友关系，先删除 friendships 中的两条记录，再插入 blocks 记录。拉黑方的好友列表和黑名单互斥。

### 跨表补全用户信息

`GetFriends` 和 `GetRequests` 返回的数据需要包含用户的昵称和头像。当前 MVP 阶段直接查 users 表，Phase 4 将改为通过 User Service RPC 调用获取。

## 面试考点

### friendships 表为什么设 UNIQUE KEY 而不是让 user_id 和 friend_id 做联合主键？

主键是 InnoDB 聚簇索引的物理排序依据，所有二级索引的叶子节点都存主键值。如果用 (user_id, friend_id) 做主键：
- 主键宽度 16 字节，不如单列 8 字节的自增 ID 紧凑
- 删除好友是高频操作——DELETE 会修改主键索引的 B+Tree 结构
- 自增 ID 做主键 + UNIQUE KEY 做业务约束，写入性能最优

### 双向存储 vs 单条记录取最小/最大值？

另一种方案是只存一条好友关系，通过 `LEAST(userA, userB)` 和 `GREATEST(userA, userB)` 查询。优点是不需要存两条，缺点是：
- 查询需要 OR 条件或函数计算，无法走简单索引
- 备注名是单向的（A 对 B 的备注 ≠ B 对 A 的备注），单条记录存备注不对称

双向存储用空间换查询效率，在 IM 这种高频读取好友列表的场景下是合理的。
