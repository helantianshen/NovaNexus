# User Service

## 职责

- 用户注册与登录
- JWT Access Token + Refresh Token 签发与管理
- 用户资料 CRUD

## API（Thrift IDL）

| 方法 | 说明 |
|------|------|
| `Register` | 注册新用户 |
| `Login` | 验证凭据，返回双 Token + 用户信息 |
| `GetUser` | 按 ID 查询用户资料 |
| `UpdateUser` | 按 ID 更新用户资料 |
| `RefreshToken` | 用 Refresh Token 换取新的 Access Token |

## 分层架构

```
internal/user/
  handler/handler.go    ← Kitex RPC 实现（请求/响应转换、错误映射）
  service/user.go       ← 业务逻辑（密码加密、Token 管理、资料更新编排）
  repo/user.go          ← 数据访问（sqlx + 手写 SQL）
  model/user.go         ← 数据模型 + 领域错误定义
```

每层依赖方向：Handler → Service → Repo → Model，Model 层不依赖任何其他层。

## 数据库设计

### users 表

| 字段 | 类型 | 说明 | 设计考量 |
|------|------|------|---------|
| id | BIGINT | 自增主键 | INT 上限 21 亿，BIGINT 边际成本极低 |
| username | VARCHAR(64) | 唯一索引 | 登录凭据，UNIQUE KEY 防并发重复注册 |
| password | VARCHAR(256) | bcrypt 密文 | bcrypt 输出 60 字符，256 留余量给未来算法升级 |
| nickname | VARCHAR(128) | 昵称 | 与 username 分离，可重复可修改 |
| status | TINYINT | 1=正常 2=禁用 | 软删除，不用 DELETE（历史消息 sender_id 不断裂） |
| created_at / updated_at | DATETIME | UTC 时间 | `ON UPDATE CURRENT_TIMESTAMP` 自动维护 |

### refresh_tokens 表

| 字段 | 说明 |
|------|------|
| user_id | 关联用户 ID（逻辑关联，无 FK 约束） |
| token | 64 字符 hex 随机字符串（非 JWT） |
| expires_at | 过期时间（存 DB 可定时清理） |

## 关键设计决策

### 为什么 Refresh Token 不是 JWT？

JWT 是无状态令牌，签发后无法单方面撤销。Refresh Token 是一次性不透明令牌，存入 DB 的好处：

1. **可撤销**：用户改密码后 `DELETE WHERE user_id = ?` 踢出所有设备
2. **Rotation 防重放**：每次刷新时删除旧 Token 插入新 Token。攻击者窃取旧 Refresh Token 并抢先刷新 → 真正的用户发现自己的 Token 失效 → 感知泄露
3. **不携带 claims**：不需要在 Token 中编码用户信息，减少泄露风险

### 为什么用 bcrypt 而不是 argon2？

bcrypt 是 Go 标准库外的首选（`golang.org/x/crypto/bcrypt`），在 Go 面试中认知度高。bcrypt 自带 salt + 抗暴力破解的 cost factor，对于 IM 项目的 MVP 阶段完全够用。argon2 是更现代的选择，但需要额外引入 `golang.org/x/crypto/argon2`，且参数调优（内存/迭代次数/并行度）更复杂——可以放在 Phase 4 作为"安全加固"一项在面试中主动提。

### BizError 为什么定义在 model 层？

`BizError` 的语义是"实体不变量违反"（用户不存在、密码错误），属于领域层概念。如果放在 service 层，handler 需要 `err.(*service.BizError)` 做类型断言，意味着 handler 穿透了 service 的抽象。放在 model 层后，service 和 handler 都 import model，依赖方向一致向内。

## 踩坑记录

| 问题 | 原因 | 修复 |
|------|------|------|
| `time.ParseDuration("7d")` 解析失败 | Go 的 `ParseDuration` 不支持 "d" 单位，只认 h/m/s/ms/us/ns | 改为 "168h" |
| 时区偏移 8 小时 | DSN `loc=Local` 导致 MySQL 驱动做时区转换 | DSN 改为 `loc=UTC`，全服务统一 UTC |
| `ctx.Value()` vs `c.GetInt64()` | Hertz 的 `c.Set()` 和 Go context 的 `ctx.Value()` 不是同一个存储 | 统一使用 `c.GetInt64()` 读取 |
