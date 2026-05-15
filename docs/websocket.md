# WebSocket 实时推送

## 职责

- HTTP → WebSocket 协议升级
- 用户连接池管理（userID → WS Conn 映射）
- 心跳保活（Ping/Pong）
- 消息实时推送（在线送达）
- 客户端 ACK 处理（标记已读）
- 离线消息暂存与补推

## WebSocket 端点

```
GET /ws?token={jwt}
```

token 通过 query param 传递（WebSocket 协议在浏览器端无法携带自定义 HTTP Header）。

## 架构设计

### 组件关系

```
Gateway main.go
  ├── Hub (连接池 + 心跳 + 离线队列)
  │     ├── conns map[int64]*ws.Conn     ← 用户 ID → WS 连接
  │     ├── readPump()                    ← 阻塞读循环（60s pong 超时）
  │     ├── writePump()                   ← goroutine 定时 ping（30s 间隔）
  │     ├── StoreOffline()               ← Redis LPUSH 离线消息
  │     └── DrainOffline()               ← Redis LRANGE + DEL 上线补推
  │
  └── WsHandler (HTTP 升级 + JWT 校验)
        └── upgrader.Upgrade(c, callback)
              └── callback: hub.Register → hub.StartPump
```

### 为什么 readPump 必须同步阻塞？

`hertz-contrib/websocket` 插件的 `Upgrade` 方法内部使用 `ctx.Hijack()` 获取原始 TCP 连接。Hijack 的回调函数返回后，插件会回收写缓冲区。如果 readPump 在 goroutine 中异步运行，Hijack 回调会立即返回 → 缓冲区回收 → 连接可能被破坏。

所以 `StartPump` 中 `readPump` 同步阻塞运行（直到连接断开才返回），只把 `writePump` 放到 goroutine 中：

```go
func (h *Hub) StartPump(userID int64, conn *ws.Conn) {
    go h.writePump(userID, conn)  // goroutine，定时发 ping
    h.readPump(userID, conn)       // 阻塞，直到连接断开
}
```

### 连接生命周期

```
客户端连接
  │
  ▼
GET /ws?token={jwt}
  │
  ├─ token 无效 → 401
  │
  └─ token 有效 → HTTP 101 Switching Protocols
                    │
                    ▼
                  hub.Register(userID, conn)
                    │
                    ├─ 如果已有旧连接 → 关闭旧连接（单设备策略）
                    ├─ conns[userID] = conn
                    ├─ DrainOffline(userID) → 补推离线消息
                    │
                    ▼
                  hub.StartPump(userID, conn)
                    │
                    ├── writePump (goroutine) ─── 每 30s → Ping
                    │       │
                    │       └── Ping 失败 → Unregister → 清理
                    │
                    └── readPump (阻塞) ─── 等待客户端消息
                            │
                            ├── Pong → 重置读超时
                            ├── ACK  → ackHandler(msgIDs) → MarkRead RPC
                            └── 超时/断开 → Unregister → 清理
```

### 心跳参数

| 参数 | 值 | 理由 |
|------|-----|------|
| Ping 间隔 | 30s | 检测死连接，不造成明显耗电 |
| Pong 超时 | 60s | 给 30s 容错窗口——允许丢失一次 ping |
| 写超时 | 10s | 单次写入的最大等待时间 |

## 消息推送的两条路径

```
Alice 发消息 → Message Service 入库
    │
    ▼
Gateway: hub.SendToUser(receiverID, payload)
    │
    ├── 在线 ── conn.WriteJSON(payload) ── 实时送达
    │                                        └── 标记 status=delivered
    │
    └── 不在线 ── StoreOffline(receiverID, payload)
                   │
                   ▼
                Redis List: LPUSH → LTRIM(0, 199)
                   │
                   ▼
               用户上线 → DrainOffline
                   │
                   ├── LRANGE 取出全部消息
                   ├── DEL 删除 key
                   └── WriteMessage × N 逐条推送
```

## 离线消息存储

```
Redis Key:  offline:msg:{userID}
数据类型:   List
操作:
  写入 → LPUSH + LTRIM（保留最新 200 条）
  读取 → LRANGE 0 -1（取全部）
  清理 → DEL（推送后立即删除）
```

选择 List 而非 ZSET 的理由：离线消息不需要按时间范围查询，上线时一次性全部取走。List 的 LPUSH/LRANGE/DEL 都是 O(1)，比 ZSET 更轻。

## 客户端协议

### 服务端 → 客户端

**新消息推送：**
```json
{"type":"new_message","data":{"msg_id":7,"from_id":1,"to_id":2,"chat_type":1,"content_type":1,"content":"Hello","created_at":"2026-04-30T12:00:00Z"}}
```

**心跳（自动，客户端无需处理）：** WebSocket Ping 帧

### 客户端 → 服务端

**ACK（标记已读）：**
```json
{"type":"ack","msg_ids":[7,8,9]}
```

**心跳响应（自动，客户端无需处理）：** WebSocket Pong 帧

## 踩坑记录

| 问题 | 原因 | 修复 |
|------|------|------|
| WS 连接后立即断开 | `readPump` 在 goroutine 中运行，Hijack 回调提前返回导致缓冲区回收 | readPump 改为同步阻塞运行 |
| 起初用 gorilla/websocket 需要独立端口 | gorilla 对接的是标准库 `http.ResponseWriter`，Hertz 的 context 不兼容 | 改用 CloudWeGo 官方 `hertz-contrib/websocket` 插件，统一到 8080 端口 |

## 面试考点

### WebSocket 和 HTTP 长轮询的区别？

| | WebSocket | 长轮询 |
|------|-----------|--------|
| 连接模型 | 全双工，一次握手后持续复用 | 半双工，每次请求新建连接 |
| 消息延迟 | 毫秒级（服务端直接 push） | 平均 500ms（取决于轮询间隔） |
| 带宽消耗 | 帧头仅 2-6 字节 | 每次请求带完整 HTTP 头 |
| 适用场景 | 实时性要求高（IM、游戏、协作编辑） | 兼容性好（防火墙/代理友好） |

微信用长轮询而不是 WebSocket 是因为国内弱网环境和省电需求（自定义 Mars 协议），不是技术更优——是业务权衡。面试时如果被问到"为什么不用长轮询"，先说明 WebSocket 的优势，再补充微信的例外情况展示知识广度。

### 如何支持多设备同时在线？

当前实现是单设备策略（`Register` 会关闭旧连接）。多设备改造方案：

1. `conns` 从 `map[int64]*ws.Conn` 改为 `map[int64]map[string]*ws.Conn`（userID → deviceID → conn）
2. 推送时遍历用户的所有设备连接
3. ACK 只标记当前设备的已读状态

### 如何防止连接泄漏？

三层防护：
1. **readPump 的 60s pong 超时**：客户端断网不回应 pong → 读超时 → 连接关闭
2. **writePump 的 ping 失败**：发 ping 时发现连接已断开 → Unregister
3. **defer Unregister**：readPump 和 writePump 退出时都会 defer 调用 Unregister，保证 map 中不留僵尸连接
