# Group Service

## 职责

- 群组创建与解散
- 成员管理（加入/退出/踢出）
- 角色管理（群主/管理员/成员三级）
- 群公告管理
- 跨表补全群信息（群主昵称、成员昵称头像）

## API（Thrift IDL）

| 方法 | 说明 |
|------|------|
| `CreateGroup` | 创建群（创建者自动成为群主） |
| `DissolveGroup` | 解散群（仅群主） |
| `JoinGroup` | 加入群（公开群直接加，私有群需邀请——Phase 3.4） |
| `LeaveGroup` | 退出群（群主不能直接退出） |
| `KickMember` | 踢出成员（群主/管理员，不能踢群主和自己） |
| `GetGroupInfo` | 获取群信息（含成员数、群主昵称） |
| `GetMembers` | 获取群成员列表（含昵称头像，按角色排序） |
| `GetUserGroups` | 获取用户加入的群列表 |
| `SetAnnouncement` | 设置群公告（群主/管理员） |
| `SetRole` | 设置成员角色（仅群主） |

## HTTP 端点

| 方法 | 路径 | 鉴权 | 说明 |
|------|------|------|------|
| POST | `/api/v1/groups` | Bearer JWT | 创建群 `{"name":"...","type":1}` |
| DELETE | `/api/v1/groups/:group_id` | Bearer JWT | 解散群 |
| POST | `/api/v1/groups/:group_id/join` | Bearer JWT | 加入群 |
| POST | `/api/v1/groups/:group_id/leave` | Bearer JWT | 退出群 |
| DELETE | `/api/v1/groups/:group_id/members/:member_id` | Bearer JWT | 踢出成员 |
| GET | `/api/v1/groups/:group_id` | Bearer JWT | 群信息 |
| GET | `/api/v1/groups/:group_id/members` | Bearer JWT | 成员列表 |
| GET | `/api/v1/groups/mine` | Bearer JWT | 我的群列表 |
| PUT | `/api/v1/groups/:group_id/announcement` | Bearer JWT | 设置公告 |
| PUT | `/api/v1/groups/:group_id/members/:member_id/role` | Bearer JWT | 设置角色 `{"role":2}` |

## 数据库设计

### groups_t 表

| 字段 | 说明 |
|------|------|
| name | 群名称 |
| owner_id | 群主 ID |
| announcement | 群公告（最长 1024 字符） |
| type | 1=public(自由加入) 2=private(需邀请) |

表名用 `groups_t` 而非 `groups`，因为 `groups` 是 MySQL 保留关键字（`GROUP BY`）。

### group_members 表

| 字段 | 说明 |
|------|------|
| group_id / user_id | 联合唯一索引 `uk_group_user` |
| role | 1=群主 2=管理员 3=成员 |

UNIQUE KEY 保证每个群内同一用户只有一条成员记录。

## 业务逻辑设计

### 创建群——事务性操作

`InsertGroup` 在事务中执行两步：INSERT groups_t → INSERT group_members(owner)。如果第二步失败，第一步自动回滚，保证不会出现"群创建了但没有群主"的脏数据。

### 角色权限矩阵

| 操作 | 群主 | 管理员 | 普通成员 |
|------|:---:|:---:|:---:|
| 创建群 | ✅ | ✅ | ✅ |
| 解散群 | ✅ | ✗ | ✗ |
| 加入群 | ✅ | ✅ | ✅ |
| 退出群 | ✗ | ✅ | ✅ |
| 踢出成员 | ✅ | ✅ | ✗ |
| 设置公告 | ✅ | ✅ | ✗ |
| 设置角色 | ✅ | ✗ | ✗ |

群主不能退出（需先转让或解散），普通成员不能踢人，角色管理仅群主可操作。

### 成员列表排序

```sql
ORDER BY role ASC, joined_at ASC
```

群主(1) → 管理员(2) → 成员(3)，同角色按加入时间升序。显示时群主永远在最前面。

## 面试考点

### 为什么创建群用事务？

两个 INSERT（群 + 群主成员记录）必须同时成功或同时失败。不用事务的后果：groups 插入了但 group_members 插入失败 → 群存在但没有群主 → 后续所有需要群主权限的操作都找不到人。事务保证原子性。

### `uk_group_user` 为什么是 UNIQUE KEY 而不是让 group_id + user_id 做主键？

和 friendships 表同样的理由：自增 ID 做主键写入性能最优，UNIQUE KEY 只做业务约束。主键影响所有二级索引的叶子节点大小，8 字节 vs 16 字节的差异在百万级群成员的表上会放大。

### 群成员列表为什么不需要分页？

单个群的人数通常有限（几十到几百人），不需要分页。如果群规模很大（如万人大群），成员列表应该改用"按字母序分页加载"或"只拉前 N 个活跃成员 + 搜索"，但这不是 MVP 阶段的需求。
