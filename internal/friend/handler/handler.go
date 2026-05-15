package handler

import (
	"context"

	friendpb "github.com/novanexus/novanexus/kitex_gen/friend"
	"github.com/novanexus/novanexus/internal/friend/model"
	"github.com/novanexus/novanexus/internal/friend/service"
	"github.com/novanexus/novanexus/pkg/errcode"
)

var _ friendpb.FriendService = (*FriendHandler)(nil)

type FriendHandler struct {
	svc *service.FriendService
}

func NewFriendHandler(svc *service.FriendService) *FriendHandler {
	return &FriendHandler{svc: svc}
}

func bizErr(err error) (int32, string) {
	if biz, ok := err.(*model.BizError); ok {
		return biz.Code, biz.Msg
	}
	return errcode.InternalError, errcode.Msg(errcode.InternalError)
}

func (h *FriendHandler) SendRequest(ctx context.Context, req *friendpb.SendRequestReq) (*friendpb.SendRequestResp, error) {
	resp := &friendpb.SendRequestResp{Base: &friendpb.BaseResp{}}
	msg := ""
	if req.IsSetMessage() {
		msg = *req.Message
	}
	id, err := h.svc.SendRequest(ctx, req.FromId, req.ToId, msg)
	if err != nil {
		resp.Base.Code, resp.Base.Msg = bizErr(err)
		return resp, nil
	}
	resp.RequestId = &id
	return resp, nil
}

func (h *FriendHandler) HandleRequest(ctx context.Context, req *friendpb.HandleRequestReq) (*friendpb.HandleRequestResp, error) {
	resp := &friendpb.HandleRequestResp{Base: &friendpb.BaseResp{}}
	if err := h.svc.HandleRequest(ctx, req.UserId, req.RequestId, req.Action); err != nil {
		resp.Base.Code, resp.Base.Msg = bizErr(err)
	}
	return resp, nil
}

func (h *FriendHandler) DeleteFriend(ctx context.Context, req *friendpb.DeleteFriendReq) (*friendpb.DeleteFriendResp, error) {
	resp := &friendpb.DeleteFriendResp{Base: &friendpb.BaseResp{}}
	if err := h.svc.DeleteFriend(ctx, req.UserId, req.FriendId); err != nil {
		resp.Base.Code, resp.Base.Msg = bizErr(err)
	}
	return resp, nil
}

func (h *FriendHandler) GetFriends(ctx context.Context, req *friendpb.GetFriendsReq) (*friendpb.GetFriendsResp, error) {
	resp := &friendpb.GetFriendsResp{Base: &friendpb.BaseResp{}}
	friends, err := h.svc.GetFriends(ctx, req.UserId)
	if err != nil {
		resp.Base.Code, resp.Base.Msg = bizErr(err)
		return resp, nil
	}
	resp.Friends = make([]*friendpb.FriendInfo, len(friends))
	for i, f := range friends {
		resp.Friends[i] = &friendpb.FriendInfo{
			UserId:    f.UserID,
			Nickname:  f.Nickname,
			Avatar:    f.Avatar,
			Remark:    &f.Remark,
			IsOnline:  f.IsOnline,
			CreatedAt: f.CreatedAt,
		}
	}
	return resp, nil
}

func (h *FriendHandler) GetRequests(ctx context.Context, req *friendpb.GetRequestsReq) (*friendpb.GetRequestsResp, error) {
	resp := &friendpb.GetRequestsResp{Base: &friendpb.BaseResp{}}
	reqs, err := h.svc.GetRequests(ctx, req.UserId)
	if err != nil {
		resp.Base.Code, resp.Base.Msg = bizErr(err)
		return resp, nil
	}
	resp.Requests = make([]*friendpb.FriendRequestInfo, len(reqs))
	for i, r := range reqs {
		ri := &friendpb.FriendRequestInfo{
			RequestId:    r.RequestID,
			FromId:       r.FromID,
			FromNickname: r.FromNickname,
			FromAvatar:   r.FromAvatar,
			ToId:         r.ToID,
			Status:       r.Status,
			CreatedAt:    r.CreatedAt,
		}
		ri.Message = &r.Message
		resp.Requests[i] = ri
	}
	return resp, nil
}

func (h *FriendHandler) SetRemark(ctx context.Context, req *friendpb.SetRemarkReq) (*friendpb.SetRemarkResp, error) {
	resp := &friendpb.SetRemarkResp{Base: &friendpb.BaseResp{}}
	if err := h.svc.SetRemark(ctx, req.UserId, req.FriendId, req.Remark); err != nil {
		resp.Base.Code, resp.Base.Msg = bizErr(err)
	}
	return resp, nil
}

func (h *FriendHandler) BlockUser(ctx context.Context, req *friendpb.BlockUserReq) (*friendpb.BlockUserResp, error) {
	resp := &friendpb.BlockUserResp{Base: &friendpb.BaseResp{}}
	if err := h.svc.BlockUser(ctx, req.UserId, req.BlockedId); err != nil {
		resp.Base.Code, resp.Base.Msg = bizErr(err)
	}
	return resp, nil
}

func (h *FriendHandler) UnblockUser(ctx context.Context, req *friendpb.UnblockUserReq) (*friendpb.UnblockUserResp, error) {
	resp := &friendpb.UnblockUserResp{Base: &friendpb.BaseResp{}}
	if err := h.svc.UnblockUser(ctx, req.UserId, req.BlockedId); err != nil {
		resp.Base.Code, resp.Base.Msg = bizErr(err)
	}
	return resp, nil
}

func (h *FriendHandler) GetBlockList(ctx context.Context, req *friendpb.GetBlockListReq) (*friendpb.GetBlockListResp, error) {
	resp := &friendpb.GetBlockListResp{Base: &friendpb.BaseResp{}}
	ids, err := h.svc.GetBlockList(ctx, req.UserId)
	if err != nil {
		resp.Base.Code, resp.Base.Msg = bizErr(err)
		return resp, nil
	}
	resp.BlockedIds = ids
	return resp, nil
}

func (h *FriendHandler) CheckBlocked(ctx context.Context, req *friendpb.CheckBlockedReq) (*friendpb.CheckBlockedResp, error) {
	resp := &friendpb.CheckBlockedResp{Base: &friendpb.BaseResp{}}
	blocked, err := h.svc.CheckBlocked(ctx, req.FromId, req.ToId)
	if err != nil {
		resp.Base.Code, resp.Base.Msg = bizErr(err)
		return resp, nil
	}
	resp.IsBlocked = blocked
	return resp, nil
}
