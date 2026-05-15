package ws

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	ws "github.com/hertz-contrib/websocket"
	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/redis/go-redis/v9"

	"github.com/bytedance/sonic"
)

const (
	writeWait      = 10 * time.Second // 写超时
	pongWait       = 60 * time.Second // 等待 pong 的超时
	pingPeriod     = 30 * time.Second // ping 间隔
	maxMessageSize = 4096             // 最大消息体大小
)

// WSPayload WebSocket 消息的外层 JSON 信封。
type WSPayload struct {
	Type string      `json:"type"` // "new_message", "ack", "ping"
	Data interface{} `json:"data"`
}

// NewMessageData 有新消息时推送给客户端的数据体。
type NewMessageData struct {
	MsgID       int64  `json:"msg_id"`
	FromID      int64  `json:"from_id"`
	ToID        int64  `json:"to_id"`
	ChatType    int32  `json:"chat_type"`
	ContentType int32  `json:"content_type"`
	Content     string `json:"content"`
	CreatedAt   string `json:"created_at"`
}

// AckHandler 客户端发来 ACK 消息时的回调。
type AckHandler func(userID int64, msgIDs []int64)

// PresenceHandler 用户上线/下线时的回调。
type PresenceHandler func(userID int64, online bool)

// Hub 管理所有在线用户的 WebSocket 连接，以 userID 为键。
type Hub struct {
	mu              sync.RWMutex
	conns           map[int64]*ws.Conn
	ackHandler      AckHandler
	presenceHandler PresenceHandler
	rdb             *redis.Client
}

func NewHub(rdb *redis.Client) *Hub {
	return &Hub{
		conns: make(map[int64]*ws.Conn),
		rdb:   rdb,
	}
}

// SetAckHandler 设置客户端 ACK 的回调，由 Gateway 在启动时注入。
func (h *Hub) SetAckHandler(handler AckHandler) {
	h.ackHandler = handler
}

// SetPresenceHandler 设置上线/下线回调，由 Gateway 注入 Presence 客户端调用。
func (h *Hub) SetPresenceHandler(handler PresenceHandler) {
	h.presenceHandler = handler
}

const offlineKeyPrefix = "offline:msg:"

// StoreOffline 将消息存入用户的离线队列（Redis List，左进右出）。
func (h *Hub) StoreOffline(userID int64, payload interface{}) {
	data, err := sonic.Marshal(payload)
	if err != nil {
		return
	}
	key := fmt.Sprintf("%s%d", offlineKeyPrefix, userID)
	if err := h.rdb.LPush(context.Background(), key, string(data)).Err(); err != nil {
		log.Printf("[离线] 存储失败（用户 %d）: %v", userID, err)
	}
	// 最多保留 200 条离线消息，超出删旧
	_ = h.rdb.LTrim(context.Background(), key, 0, 199).Err()
}

// DrainOffline 取出并清空用户的离线消息队列。用户上线时调用。
// 返回所有暂存的 WSPayload JSON 字符串。
func (h *Hub) DrainOffline(userID int64) []string {
	key := fmt.Sprintf("%s%d", offlineKeyPrefix, userID)
	ctx := context.Background()

	// 用 LRANGE 取全部，然后 DEL 删除 key
	messages, err := h.rdb.LRange(ctx, key, 0, -1).Result()
	if err != nil || len(messages) == 0 {
		return nil
	}
	_ = h.rdb.Del(ctx, key).Err()

	log.Printf("[离线] 用户 %d 上线，补推 %d 条消息", userID, len(messages))
	return messages
}

// Register 注册一个用户的 WebSocket 连接。如果该用户已有旧连接，先关闭旧连接
//（当前 MVP 阶段仅允许单设备在线，后续可改为多设备）。
// 注册成功后自动排空离线消息队列，补推用户不在线期间收到的消息。
func (h *Hub) Register(userID int64, conn *ws.Conn) {
	h.mu.Lock()
	if old, ok := h.conns[userID]; ok {
		old.Close()
	}
	h.conns[userID] = conn
	connCount := len(h.conns)
	h.mu.Unlock()

	log.Printf("[WS] 用户 %d 上线（当前在线: %d）", userID, connCount)

	if h.presenceHandler != nil {
		h.presenceHandler(userID, true)
	}

	// 补推离线消息
	for _, raw := range h.DrainOffline(userID) {
		conn.SetWriteDeadline(time.Now().Add(writeWait))
		if err := conn.WriteMessage(ws.TextMessage, []byte(raw)); err != nil {
			log.Printf("[离线] 补推失败（用户 %d）: %v", userID, err)
			break
		}
	}
}

// Unregister 移除用户的连接并关闭。
func (h *Hub) Unregister(userID int64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if conn, ok := h.conns[userID]; ok {
		conn.Close()
		delete(h.conns, userID)
		log.Printf("[WS] 用户 %d 下线（当前在线: %d）", userID, len(h.conns))
		if h.presenceHandler != nil {
			h.presenceHandler(userID, false)
		}
	}
}

// SendToUser 向指定用户推送一条 JSON 消息。用户不在线时返回 false。
func (h *Hub) SendToUser(userID int64, data interface{}) bool {
	h.mu.RLock()
	conn, ok := h.conns[userID]
	h.mu.RUnlock()
	if !ok {
		return false
	}
	conn.SetWriteDeadline(time.Now().Add(writeWait))
	if err := conn.WriteJSON(data); err != nil {
		log.Printf("[WS] 推送用户 %d 失败: %v", userID, err)
		h.Unregister(userID)
		return false
	}
	return true
}

// IsOnline 检查用户当前是否在线（是否有活跃的 WebSocket 连接）。
func (h *Hub) IsOnline(userID int64) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	_, ok := h.conns[userID]
	return ok
}

// StartMQConsumer 启动 RabbitMQ 消费者，将收到的消息推送到对应 WebSocket 连接。
// 需要先通过 SetMQConsumer 设置消费 channel 再调用此方法。
func (h *Hub) StartMQConsumer(deliveries <-chan amqp.Delivery) {
	go func() {
		for d := range deliveries {
			var msg NewMessageData
			if err := sonic.Unmarshal(d.Body, &msg); err != nil {
				d.Nack(false, false) // 解析失败，不重试
				continue
			}

			online := h.SendToUser(msg.ToID, WSPayload{
				Type: "new_message",
				Data: msg,
			})

			if !online {
				// 用户不在线，存入离线队列
				h.StoreOffline(msg.ToID, WSPayload{
					Type: "new_message",
					Data: msg,
				})
			}
			d.Ack(false)
		}
		log.Println("[MQ] RabbitMQ 消费者已退出")
	}()
}

// StartPump 启动连接的心跳和消息处理。
// readPump 同步阻塞执行——因为 Hertz WS 插件的 Hijack 回调内部使用了池化 buffer，
// 回调返回后 buffer 会被回收，所以读循环必须阻塞到连接断开才能退出。
// writePump 在独立 goroutine 中运行，定时发送 ping。
func (h *Hub) StartPump(userID int64, conn *ws.Conn) {
	go h.writePump(userID, conn)
	h.readPump(userID, conn)
}

// readPump 从 WebSocket 连接读取消息。设置 60 秒读超时，超时则断开。
// 收到 pong 时自动重置超时。后续 Step 2.4 会在此处理客户端发来的 ACK。
func (h *Hub) readPump(userID int64, conn *ws.Conn) {
	defer h.Unregister(userID)

	conn.SetReadLimit(maxMessageSize)
	conn.SetReadDeadline(time.Now().Add(pongWait))
	conn.SetPongHandler(func(string) error {
		conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, msgBytes, err := conn.ReadMessage()
		if err != nil {
			if ws.IsUnexpectedCloseError(err, ws.CloseGoingAway, ws.CloseNormalClosure) {
				log.Printf("[WS] 用户 %d 读错误: %v", userID, err)
			}
			break
		}

		// 尝试解析客户端发来的 JSON 消息
		var payload struct {
			Type   string  `json:"type"`
			MsgIDs []int64 `json:"msg_ids"`
		}
		if sonic.Unmarshal(msgBytes, &payload) != nil {
			continue
		}

		switch payload.Type {
		case "ack":
			if h.ackHandler != nil && len(payload.MsgIDs) > 0 {
				h.ackHandler(userID, payload.MsgIDs)
				log.Printf("[WS] 用户 %d ACK: %v", userID, payload.MsgIDs)
			}
		}
	}
}

// writePump 每 30 秒发送一次 ping 帧保持连接活跃。ping 发送失败则清理连接。
func (h *Hub) writePump(userID int64, conn *ws.Conn) {
	ticker := time.NewTicker(pingPeriod)
	defer ticker.Stop()
	defer conn.Close()

	for range ticker.C {
		h.mu.RLock()
		_, ok := h.conns[userID]
		h.mu.RUnlock()
		if !ok {
			return // 已被 Unregister 清理，退出
		}

		conn.SetWriteDeadline(time.Now().Add(writeWait))
		if err := conn.WriteMessage(ws.PingMessage, nil); err != nil {
			log.Printf("[WS] 用户 %d ping 失败: %v", userID, err)
			h.Unregister(userID)
			return
		}
	}
}
