package handler

import (
	"context"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/novanexus/novanexus/internal/gateway/rpc"
	"github.com/novanexus/novanexus/internal/gateway/ws"
	"github.com/novanexus/novanexus/pkg/errcode"
	"github.com/novanexus/novanexus/pkg/middleware"
)

type MessageHandler struct {
	cli *rpc.MessageClient
	hub *ws.Hub
}

func NewMessageHandler(cli *rpc.MessageClient, hub *ws.Hub) *MessageHandler {
	return &MessageHandler{cli: cli, hub: hub}
}

type sendMessageBody struct {
	ToID        int64  `json:"to_id" vd:"$ > 0"`
	ChatType    int32  `json:"chat_type" vd:"$ == 1 || $ == 2"`
	ContentType int32  `json:"content_type" vd:"$ >= 1 && $ <= 4"`
	Content     string `json:"content" vd:"len($) >= 1"`
}

func (h *MessageHandler) SendMessage(ctx context.Context, c *app.RequestContext) {
	userID := c.GetInt64("user_id")

	var body sendMessageBody
	if err := c.BindAndValidate(&body); err != nil {
		middleware.Error(ctx, c, errcode.InvalidParam, err.Error())
		return
	}

	resp, err := h.cli.SendMessage(ctx, userID, body.ToID, body.ChatType, body.ContentType, body.Content)
	if err != nil {
		middleware.Error(ctx, c, errcode.InternalError, err.Error())
		return
	}

	// 消息入库成功后，如果接收者在线，通过 WebSocket 实时推送；
	// 如果不在线，存入 Redis 离线队列，等用户上线时补推。
	msgID := int64(0)
	if resp.IsSetMsgId() {
		msgID = *resp.MsgId
	}
	createdAt := ""
	if resp.IsSetCreatedAt() {
		createdAt = *resp.CreatedAt
	}

	payload := ws.WSPayload{
		Type: "new_message",
		Data: ws.NewMessageData{
			MsgID:       msgID,
			FromID:      userID,
			ToID:        body.ToID,
			ChatType:    body.ChatType,
			ContentType: body.ContentType,
			Content:     body.Content,
			CreatedAt:   createdAt,
		},
	}

	if !h.hub.SendToUser(body.ToID, payload) {
		// 用户不在线，存入离线队列
		h.hub.StoreOffline(body.ToID, payload)
	}

	middleware.Success(ctx, c, resp)
}

type getHistoryQuery struct {
	PeerID     int64  `query:"peer_id" vd:"$ > 0"`
	ChatType   int32  `query:"chat_type" vd:"$ == 1 || $ == 2"`
	BeforeTime *int64 `query:"before_time"`
	Limit      int32  `query:"limit" vd:"$ > 0 && $ <= 100"`
}

func (h *MessageHandler) GetHistory(ctx context.Context, c *app.RequestContext) {
	userID := c.GetInt64("user_id")

	var query getHistoryQuery
	if err := c.BindAndValidate(&query); err != nil {
		middleware.Error(ctx, c, errcode.InvalidParam, err.Error())
		return
	}
	if query.Limit == 0 {
		query.Limit = 20
	}

	resp, err := h.cli.GetHistory(ctx, userID, query.PeerID, query.ChatType, query.BeforeTime, query.Limit)
	if err != nil {
		middleware.Error(ctx, c, errcode.InternalError, err.Error())
		return
	}
	middleware.Success(ctx, c, resp)
}

// MarkRead 将一批消息标记为已读。
type markReadBody struct {
	MsgIDs []int64 `json:"msg_ids" vd:"len($) >= 1"`
}

func (h *MessageHandler) MarkRead(ctx context.Context, c *app.RequestContext) {
	userID := c.GetInt64("user_id")

	var body markReadBody
	if err := c.BindAndValidate(&body); err != nil {
		middleware.Error(ctx, c, errcode.InvalidParam, err.Error())
		return
	}

	resp, err := h.cli.MarkRead(ctx, userID, body.MsgIDs)
	if err != nil {
		middleware.Error(ctx, c, errcode.InternalError, err.Error())
		return
	}
	middleware.Success(ctx, c, resp)
}

// GetUnreadCount 查询某个会话中发给当前用户的未读消息数。
type unreadQuery struct {
	PeerID   int64 `query:"peer_id" vd:"$ > 0"`
	ChatType int32 `query:"chat_type" vd:"$ == 1 || $ == 2"`
}

func (h *MessageHandler) GetUnreadCount(ctx context.Context, c *app.RequestContext) {
	userID := c.GetInt64("user_id")

	var query unreadQuery
	if err := c.BindAndValidate(&query); err != nil {
		middleware.Error(ctx, c, errcode.InvalidParam, err.Error())
		return
	}

	resp, err := h.cli.GetUnreadCount(ctx, userID, query.PeerID, query.ChatType)
	if err != nil {
		middleware.Error(ctx, c, errcode.InternalError, err.Error())
		return
	}
	middleware.Success(ctx, c, resp)
}
