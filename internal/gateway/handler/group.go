package handler

import (
	"context"
	"strconv"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/novanexus/novanexus/internal/gateway/rpc"
	"github.com/novanexus/novanexus/pkg/errcode"
	"github.com/novanexus/novanexus/pkg/middleware"
)

type GroupHandler struct {
	cli *rpc.GroupClient
}

func NewGroupHandler(cli *rpc.GroupClient) *GroupHandler {
	return &GroupHandler{cli: cli}
}

func (h *GroupHandler) CreateGroup(ctx context.Context, c *app.RequestContext) {
	userID := c.GetInt64("user_id")
	var body struct {
		Name   string `json:"name" vd:"len($) >= 1"`
		Avatar string `json:"avatar"`
		Type   int32  `json:"type"`
	}
	if err := c.BindAndValidate(&body); err != nil {
		middleware.Error(ctx, c, errcode.InvalidParam, err.Error())
		return
	}
	resp, err := h.cli.CreateGroup(ctx, userID, body.Name, body.Avatar, body.Type)
	if err != nil {
		middleware.Error(ctx, c, errcode.InternalError, err.Error())
		return
	}
	middleware.Success(ctx, c, resp)
}

func (h *GroupHandler) DissolveGroup(ctx context.Context, c *app.RequestContext) {
	userID := c.GetInt64("user_id")
	groupID, _ := strconv.ParseInt(c.Param("group_id"), 10, 64)
	resp, err := h.cli.DissolveGroup(ctx, userID, groupID)
	if err != nil {
		middleware.Error(ctx, c, errcode.InternalError, err.Error())
		return
	}
	middleware.Success(ctx, c, resp)
}

func (h *GroupHandler) JoinGroup(ctx context.Context, c *app.RequestContext) {
	userID := c.GetInt64("user_id")
	groupID, _ := strconv.ParseInt(c.Param("group_id"), 10, 64)
	resp, err := h.cli.JoinGroup(ctx, userID, groupID)
	if err != nil {
		middleware.Error(ctx, c, errcode.InternalError, err.Error())
		return
	}
	middleware.Success(ctx, c, resp)
}

func (h *GroupHandler) LeaveGroup(ctx context.Context, c *app.RequestContext) {
	userID := c.GetInt64("user_id")
	groupID, _ := strconv.ParseInt(c.Param("group_id"), 10, 64)
	resp, err := h.cli.LeaveGroup(ctx, userID, groupID)
	if err != nil {
		middleware.Error(ctx, c, errcode.InternalError, err.Error())
		return
	}
	middleware.Success(ctx, c, resp)
}

func (h *GroupHandler) KickMember(ctx context.Context, c *app.RequestContext) {
	userID := c.GetInt64("user_id")
	groupID, _ := strconv.ParseInt(c.Param("group_id"), 10, 64)
	memberID, _ := strconv.ParseInt(c.Param("member_id"), 10, 64)
	resp, err := h.cli.KickMember(ctx, userID, groupID, memberID)
	if err != nil {
		middleware.Error(ctx, c, errcode.InternalError, err.Error())
		return
	}
	middleware.Success(ctx, c, resp)
}

func (h *GroupHandler) GetGroupInfo(ctx context.Context, c *app.RequestContext) {
	groupID, _ := strconv.ParseInt(c.Param("group_id"), 10, 64)
	resp, err := h.cli.GetGroupInfo(ctx, groupID)
	if err != nil {
		middleware.Error(ctx, c, errcode.InternalError, err.Error())
		return
	}
	middleware.Success(ctx, c, resp)
}

func (h *GroupHandler) GetMembers(ctx context.Context, c *app.RequestContext) {
	groupID, _ := strconv.ParseInt(c.Param("group_id"), 10, 64)
	resp, err := h.cli.GetMembers(ctx, groupID)
	if err != nil {
		middleware.Error(ctx, c, errcode.InternalError, err.Error())
		return
	}
	middleware.Success(ctx, c, resp)
}

func (h *GroupHandler) GetUserGroups(ctx context.Context, c *app.RequestContext) {
	userID := c.GetInt64("user_id")
	resp, err := h.cli.GetUserGroups(ctx, userID)
	if err != nil {
		middleware.Error(ctx, c, errcode.InternalError, err.Error())
		return
	}
	middleware.Success(ctx, c, resp)
}

func (h *GroupHandler) SetAnnouncement(ctx context.Context, c *app.RequestContext) {
	userID := c.GetInt64("user_id")
	groupID, _ := strconv.ParseInt(c.Param("group_id"), 10, 64)
	var body struct {
		Announcement string `json:"announcement" vd:"len($) >= 1"`
	}
	if err := c.BindAndValidate(&body); err != nil {
		middleware.Error(ctx, c, errcode.InvalidParam, err.Error())
		return
	}
	resp, err := h.cli.SetAnnouncement(ctx, userID, groupID, body.Announcement)
	if err != nil {
		middleware.Error(ctx, c, errcode.InternalError, err.Error())
		return
	}
	middleware.Success(ctx, c, resp)
}

func (h *GroupHandler) SetRole(ctx context.Context, c *app.RequestContext) {
	userID := c.GetInt64("user_id")
	groupID, _ := strconv.ParseInt(c.Param("group_id"), 10, 64)
	memberID, _ := strconv.ParseInt(c.Param("member_id"), 10, 64)
	var body struct {
		Role int32 `json:"role" vd:"$ == 2 || $ == 3"`
	}
	if err := c.BindAndValidate(&body); err != nil {
		middleware.Error(ctx, c, errcode.InvalidParam, err.Error())
		return
	}
	resp, err := h.cli.SetRole(ctx, userID, groupID, memberID, body.Role)
	if err != nil {
		middleware.Error(ctx, c, errcode.InternalError, err.Error())
		return
	}
	middleware.Success(ctx, c, resp)
}
