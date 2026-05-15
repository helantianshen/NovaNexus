package handler

import (
	"context"
	"time"

	messagepb "github.com/novanexus/novanexus/kitex_gen/message"
	"github.com/novanexus/novanexus/internal/message/model"
	"github.com/novanexus/novanexus/internal/message/service"
	"github.com/novanexus/novanexus/pkg/errcode"
)

func bizErr(err error) (int32, string) {
	if biz, ok := err.(*model.BizError); ok {
		return biz.Code, biz.Msg
	}
	return errcode.InternalError, errcode.Msg(errcode.InternalError)
}

var _ messagepb.MessageService = (*MessageHandler)(nil)

type MessageHandler struct {
	svc *service.MessageService
}

func NewMessageHandler(svc *service.MessageService) *MessageHandler {
	return &MessageHandler{svc: svc}
}

func (h *MessageHandler) SendMessage(ctx context.Context, req *messagepb.SendMessageRequest) (*messagepb.SendMessageResponse, error) {
	resp := &messagepb.SendMessageResponse{Base: &messagepb.BaseResp{}}

	msg, err := h.svc.SendMessage(ctx, req.FromId, req.ToId, req.ChatType, req.ContentType, req.Content)
	if err != nil {
		resp.Base.Code, resp.Base.Msg = bizErr(err)
		return resp, nil
	}

	resp.MsgId = &msg.ID
	createdAt := msg.CreatedAt.Format(time.RFC3339)
	resp.CreatedAt = &createdAt
	return resp, nil
}

func (h *MessageHandler) GetHistory(ctx context.Context, req *messagepb.GetHistoryRequest) (*messagepb.GetHistoryResponse, error) {
	resp := &messagepb.GetHistoryResponse{Base: &messagepb.BaseResp{}}

	beforeTime := int64(0)
	if req.IsSetBeforeTime() {
		beforeTime = *req.BeforeTime
	}

	msgs, hasMore, err := h.svc.GetHistory(ctx, req.UserId, req.PeerId, req.ChatType, beforeTime, req.Limit)
	if err != nil {
		resp.Base.Code, resp.Base.Msg = bizErr(err)
		return resp, nil
	}

	resp.Messages = make([]*messagepb.MessageInfo, len(msgs))
	for i, m := range msgs {
		resp.Messages[i] = modelToInfo(&m)
	}
	resp.HasMore = &hasMore
	return resp, nil
}

func (h *MessageHandler) MarkRead(ctx context.Context, req *messagepb.MarkReadRequest) (*messagepb.MarkReadResponse, error) {
	resp := &messagepb.MarkReadResponse{Base: &messagepb.BaseResp{}}

	if err := h.svc.MarkRead(ctx, req.UserId, req.MsgIds); err != nil {
		resp.Base.Code, resp.Base.Msg = bizErr(err)
		return resp, nil
	}
	return resp, nil
}

func (h *MessageHandler) GetUnreadCount(ctx context.Context, req *messagepb.GetUnreadCountRequest) (*messagepb.GetUnreadCountResponse, error) {
	resp := &messagepb.GetUnreadCountResponse{Base: &messagepb.BaseResp{}}

	count, err := h.svc.GetUnreadCount(ctx, req.UserId, req.PeerId, req.ChatType)
	if err != nil {
		resp.Base.Code, resp.Base.Msg = bizErr(err)
		return resp, nil
	}
	resp.Count = &count
	return resp, nil
}

func modelToInfo(m *model.Message) *messagepb.MessageInfo {
	return &messagepb.MessageInfo{
		MsgId:       m.ID,
		FromId:      m.FromID,
		ToId:        m.ToID,
		ChatType:    m.ChatType,
		ContentType: m.ContentType,
		Content:     m.Content,
		Status:      m.Status,
		CreatedAt:   m.CreatedAt.Format(time.RFC3339),
	}
}
