package handler

import (
	"context"
	"time"

	presencepb "github.com/novanexus/novanexus/kitex_gen/presence"
	"github.com/novanexus/novanexus/internal/presence/model"
	"github.com/novanexus/novanexus/internal/presence/service"
	"github.com/novanexus/novanexus/pkg/errcode"
)

var _ presencepb.PresenceService = (*PresenceHandler)(nil)

type PresenceHandler struct {
	svc *service.PresenceService
}

func NewPresenceHandler(svc *service.PresenceService) *PresenceHandler {
	return &PresenceHandler{svc: svc}
}

func bizErr(err error) (int32, string) {
	if biz, ok := err.(*model.BizError); ok {
		return biz.Code, biz.Msg
	}
	return errcode.InternalError, errcode.Msg(errcode.InternalError)
}

func (h *PresenceHandler) Online(ctx context.Context, req *presencepb.OnlineReq) (*presencepb.OnlineResp, error) {
	resp := &presencepb.OnlineResp{Base: &presencepb.BaseResp{}}
	if err := h.svc.Online(ctx, req.UserId); err != nil {
		resp.Base.Code, resp.Base.Msg = bizErr(err)
	}
	return resp, nil
}

func (h *PresenceHandler) Offline(ctx context.Context, req *presencepb.OfflineReq) (*presencepb.OfflineResp, error) {
	resp := &presencepb.OfflineResp{Base: &presencepb.BaseResp{}}
	if err := h.svc.Offline(ctx, req.UserId); err != nil {
		resp.Base.Code, resp.Base.Msg = bizErr(err)
	}
	return resp, nil
}

func (h *PresenceHandler) GetStatus(ctx context.Context, req *presencepb.GetStatusReq) (*presencepb.GetStatusResp, error) {
	resp := &presencepb.GetStatusResp{Base: &presencepb.BaseResp{}}
	status, err := h.svc.GetStatus(ctx, req.UserId)
	if err != nil {
		resp.Base.Code, resp.Base.Msg = bizErr(err)
		return resp, nil
	}
	resp.IsOnline = status.IsOnline
	if !status.LastOnline.IsZero() {
		ts := status.LastOnline.Format(time.RFC3339)
		resp.LastOnline = &ts
	}
	return resp, nil
}

func (h *PresenceHandler) BatchGetStatus(ctx context.Context, req *presencepb.BatchGetStatusReq) (*presencepb.BatchGetStatusResp, error) {
	resp := &presencepb.BatchGetStatusResp{Base: &presencepb.BaseResp{}}
	statuses, err := h.svc.BatchGetStatus(ctx, req.UserIds)
	if err != nil {
		resp.Base.Code, resp.Base.Msg = bizErr(err)
		return resp, nil
	}
	resp.Statuses = statuses
	return resp, nil
}
