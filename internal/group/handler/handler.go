package handler

import (
	"context"

	grouppb "github.com/novanexus/novanexus/kitex_gen/group"
	"github.com/novanexus/novanexus/internal/group/model"
	"github.com/novanexus/novanexus/internal/group/service"
	"github.com/novanexus/novanexus/pkg/errcode"
)

var _ grouppb.GroupService = (*GroupHandler)(nil)

type GroupHandler struct {
	svc *service.GroupService
}

func NewGroupHandler(svc *service.GroupService) *GroupHandler {
	return &GroupHandler{svc: svc}
}

func bizErr(err error) (int32, string) {
	if biz, ok := err.(*model.BizError); ok {
		return biz.Code, biz.Msg
	}
	return errcode.InternalError, errcode.Msg(errcode.InternalError)
}

func (h *GroupHandler) CreateGroup(ctx context.Context, req *grouppb.CreateGroupReq) (*grouppb.CreateGroupResp, error) {
	resp := &grouppb.CreateGroupResp{Base: &grouppb.BaseResp{}}
	avatar := ""
	groupType := int32(2)
	if req.IsSetAvatar() {
		avatar = *req.Avatar
	}
	if req.IsSetType() {
		groupType = *req.Type
	}
	id, err := h.svc.CreateGroup(ctx, req.OwnerId, req.Name, avatar, groupType)
	if err != nil {
		resp.Base.Code, resp.Base.Msg = bizErr(err)
		return resp, nil
	}
	resp.GroupId = &id
	return resp, nil
}

func (h *GroupHandler) DissolveGroup(ctx context.Context, req *grouppb.DissolveGroupReq) (*grouppb.DissolveGroupResp, error) {
	resp := &grouppb.DissolveGroupResp{Base: &grouppb.BaseResp{}}
	if err := h.svc.DissolveGroup(ctx, req.UserId, req.GroupId); err != nil {
		resp.Base.Code, resp.Base.Msg = bizErr(err)
	}
	return resp, nil
}

func (h *GroupHandler) JoinGroup(ctx context.Context, req *grouppb.JoinGroupReq) (*grouppb.JoinGroupResp, error) {
	resp := &grouppb.JoinGroupResp{Base: &grouppb.BaseResp{}}
	if err := h.svc.JoinGroup(ctx, req.UserId, req.GroupId); err != nil {
		resp.Base.Code, resp.Base.Msg = bizErr(err)
	}
	return resp, nil
}

func (h *GroupHandler) LeaveGroup(ctx context.Context, req *grouppb.LeaveGroupReq) (*grouppb.LeaveGroupResp, error) {
	resp := &grouppb.LeaveGroupResp{Base: &grouppb.BaseResp{}}
	if err := h.svc.LeaveGroup(ctx, req.UserId, req.GroupId); err != nil {
		resp.Base.Code, resp.Base.Msg = bizErr(err)
	}
	return resp, nil
}

func (h *GroupHandler) KickMember(ctx context.Context, req *grouppb.KickMemberReq) (*grouppb.KickMemberResp, error) {
	resp := &grouppb.KickMemberResp{Base: &grouppb.BaseResp{}}
	if err := h.svc.KickMember(ctx, req.OperatorId, req.GroupId, req.MemberId); err != nil {
		resp.Base.Code, resp.Base.Msg = bizErr(err)
	}
	return resp, nil
}

func (h *GroupHandler) GetGroupInfo(ctx context.Context, req *grouppb.GetGroupInfoReq) (*grouppb.GetGroupInfoResp, error) {
	resp := &grouppb.GetGroupInfoResp{Base: &grouppb.BaseResp{}}
	info, err := h.svc.GetGroupInfo(ctx, req.GroupId)
	if err != nil {
		resp.Base.Code, resp.Base.Msg = bizErr(err)
		return resp, nil
	}
	resp.Info = &grouppb.GroupInfo{
		GroupId:       info.GroupID,
		Name:          info.Name,
		Avatar:        info.Avatar,
		OwnerId:       info.OwnerID,
		OwnerNickname: info.OwnerNickname,
		Announcement:  info.Announcement,
		Type:          info.Type,
		MemberCount:   info.MemberCount,
		CreatedAt:     info.CreatedAt,
	}
	return resp, nil
}

func (h *GroupHandler) GetMembers(ctx context.Context, req *grouppb.GetMembersReq) (*grouppb.GetMembersResp, error) {
	resp := &grouppb.GetMembersResp{Base: &grouppb.BaseResp{}}
	members, err := h.svc.GetMembers(ctx, req.GroupId)
	if err != nil {
		resp.Base.Code, resp.Base.Msg = bizErr(err)
		return resp, nil
	}
	resp.Members = make([]*grouppb.MemberInfo, len(members))
	for i, m := range members {
		resp.Members[i] = &grouppb.MemberInfo{
			UserId:   m.UserID,
			Nickname: m.Nickname,
			Avatar:   m.Avatar,
			Role:     m.Role,
			JoinedAt: m.JoinedAt,
		}
	}
	return resp, nil
}

func (h *GroupHandler) GetUserGroups(ctx context.Context, req *grouppb.GetUserGroupsReq) (*grouppb.GetUserGroupsResp, error) {
	resp := &grouppb.GetUserGroupsResp{Base: &grouppb.BaseResp{}}
	groups, err := h.svc.GetUserGroups(ctx, req.UserId)
	if err != nil {
		resp.Base.Code, resp.Base.Msg = bizErr(err)
		return resp, nil
	}
	resp.Groups = make([]*grouppb.GroupInfo, len(groups))
	for i, g := range groups {
		resp.Groups[i] = &grouppb.GroupInfo{
			GroupId:       g.GroupID,
			Name:          g.Name,
			Avatar:        g.Avatar,
			OwnerId:       g.OwnerID,
			OwnerNickname: g.OwnerNickname,
			Announcement:  g.Announcement,
			Type:          g.Type,
			MemberCount:   g.MemberCount,
			CreatedAt:     g.CreatedAt,
		}
	}
	return resp, nil
}

func (h *GroupHandler) SetAnnouncement(ctx context.Context, req *grouppb.SetAnnouncementReq) (*grouppb.SetAnnouncementResp, error) {
	resp := &grouppb.SetAnnouncementResp{Base: &grouppb.BaseResp{}}
	if err := h.svc.SetAnnouncement(ctx, req.UserId, req.GroupId, req.Announcement); err != nil {
		resp.Base.Code, resp.Base.Msg = bizErr(err)
	}
	return resp, nil
}

func (h *GroupHandler) SetRole(ctx context.Context, req *grouppb.SetRoleReq) (*grouppb.SetRoleResp, error) {
	resp := &grouppb.SetRoleResp{Base: &grouppb.BaseResp{}}
	if err := h.svc.SetRole(ctx, req.OperatorId, req.GroupId, req.MemberId, req.Role); err != nil {
		resp.Base.Code, resp.Base.Msg = bizErr(err)
	}
	return resp, nil
}
