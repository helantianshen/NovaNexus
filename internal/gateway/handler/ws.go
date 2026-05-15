package handler

import (
	"context"
	"log"

	"github.com/cloudwego/hertz/pkg/app"
	hzWs "github.com/hertz-contrib/websocket"

	gwWs "github.com/novanexus/novanexus/internal/gateway/ws"
	"github.com/novanexus/novanexus/pkg/auth"
)

// upgrader 负责将 HTTP 请求升级为 WebSocket 连接。
// CheckOrigin 在开发阶段允许所有来源，生产环境需限制。
var upgrader = hzWs.HertzUpgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(ctx *app.RequestContext) bool {
		return true // 开发阶段允许所有来源
	},
}

// WsHandler 处理 GET /ws 请求——将 HTTP 升级为 WebSocket。
// 认证通过 query param 中的 token 进行（WebSocket 协议无法在升级请求中携带自定义 Header）。
type WsHandler struct {
	hub      *gwWs.Hub
	tokenMgr *auth.TokenManager
}

func NewWsHandler(hub *gwWs.Hub, tokenMgr *auth.TokenManager) *WsHandler {
	return &WsHandler{hub: hub, tokenMgr: tokenMgr}
}

func (h *WsHandler) Handle(ctx context.Context, c *app.RequestContext) {
	// 从 query param 取 token 并校验
	tokenStr := c.Query("token")
	if tokenStr == "" {
		c.String(401, "缺少 token 参数")
		return
	}

	claims, err := h.tokenMgr.ParseToken(tokenStr)
	if err != nil {
		c.String(401, "token 无效或已过期")
		return
	}

	// 升级 HTTP → WebSocket
	err = upgrader.Upgrade(c, func(conn *hzWs.Conn) {
		h.hub.Register(claims.UserID, conn)
		// StartPump 内部 readPump 是阻塞的，会一直运行到连接断开
		h.hub.StartPump(claims.UserID, conn)
	})
	if err != nil {
		log.Printf("[WS] 升级失败（用户 %d）: %v", claims.UserID, err)
	}
}
