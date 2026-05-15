package handler

import (
	"context"
	"strconv"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/novanexus/novanexus/internal/gateway/rpc"
	"github.com/novanexus/novanexus/pkg/errcode"
	"github.com/novanexus/novanexus/pkg/middleware"
)

type FriendHandler struct {
	cli        *rpc.FriendClient
	presenceCli *rpc.PresenceClient
}

func NewFriendHandler(cli *rpc.FriendClient, presenceCli *rpc.PresenceClient) *FriendHandler {
	return &FriendHandler{cli: cli, presenceCli: presenceCli}
}

// SendRequest 发送好友申请。
type sendRequestBody struct {
	ToID    int64  `json:"to_id" vd:"$ > 0"`
	Message string `json:"message"`
}

func (h *FriendHandler) SendRequest(ctx context.Context, c *app.RequestContext) {
	userID := c.GetInt64("user_id")
	var body sendRequestBody
	if err := c.BindAndValidate(&body); err != nil {
		middleware.Error(ctx, c, errcode.InvalidParam, err.Error())
		return
	}
	resp, err := h.cli.SendRequest(ctx, userID, body.ToID, body.Message)
	if err != nil {
		middleware.Error(ctx, c, errcode.InternalError, err.Error())
		return
	}
	middleware.Success(ctx, c, resp)
}

// HandleRequest 同意/拒绝好友申请。
type handleRequestBody struct {
	RequestID int64 `json:"request_id" vd:"$ > 0"`
	Action    int32 `json:"action" vd:"$ == 2 || $ == 3"` // 2=同意 3=拒绝
}

func (h *FriendHandler) HandleRequest(ctx context.Context, c *app.RequestContext) {
	userID := c.GetInt64("user_id")
	var body handleRequestBody
	if err := c.BindAndValidate(&body); err != nil {
		middleware.Error(ctx, c, errcode.InvalidParam, err.Error())
		return
	}
	resp, err := h.cli.HandleRequest(ctx, userID, body.RequestID, body.Action)
	if err != nil {
		middleware.Error(ctx, c, errcode.InternalError, err.Error())
		return
	}
	middleware.Success(ctx, c, resp)
}

// DeleteFriend 删除好友。
func (h *FriendHandler) DeleteFriend(ctx context.Context, c *app.RequestContext) {
	userID := c.GetInt64("user_id")
	friendIDStr := c.Param("friend_id")
	friendID, err := strconv.ParseInt(friendIDStr, 10, 64)
	if err != nil {
		middleware.Error(ctx, c, errcode.InvalidParam, "invalid friend_id")
		return
	}
	resp, err := h.cli.DeleteFriend(ctx, userID, friendID)
	if err != nil {
		middleware.Error(ctx, c, errcode.InternalError, err.Error())
		return
	}
	middleware.Success(ctx, c, resp)
}

// GetFriends 获取好友列表（含在线状态）。
func (h *FriendHandler) GetFriends(ctx context.Context, c *app.RequestContext) {
	userID := c.GetInt64("user_id")
	resp, err := h.cli.GetFriends(ctx, userID)
	if err != nil {
		middleware.Error(ctx, c, errcode.InternalError, err.Error())
		return
	}

	// 批量查询好友在线状态
	if h.presenceCli != nil && resp.IsSetFriends() {
		ids := make([]int64, 0, len(resp.Friends))
		for _, f := range resp.Friends {
			ids = append(ids, f.UserId)
		}
		if statusResp, err := h.presenceCli.BatchGetStatus(ctx, ids); err == nil && statusResp.IsSetStatuses() {
			for _, f := range resp.Friends {
				if online, ok := statusResp.Statuses[f.UserId]; ok {
					f.IsOnline = online
				}
			}
		}
	}

	middleware.Success(ctx, c, resp)
}

// GetRequests 获取收到的申请列表。
func (h *FriendHandler) GetRequests(ctx context.Context, c *app.RequestContext) {
	userID := c.GetInt64("user_id")
	resp, err := h.cli.GetRequests(ctx, userID)
	if err != nil {
		middleware.Error(ctx, c, errcode.InternalError, err.Error())
		return
	}
	middleware.Success(ctx, c, resp)
}

// SetRemark 设置好友备注。
type setRemarkBody struct {
	Remark string `json:"remark" vd:"len($) >= 1"`
}

func (h *FriendHandler) SetRemark(ctx context.Context, c *app.RequestContext) {
	userID := c.GetInt64("user_id")
	friendIDStr := c.Param("friend_id")
	friendID, err := strconv.ParseInt(friendIDStr, 10, 64)
	if err != nil {
		middleware.Error(ctx, c, errcode.InvalidParam, "invalid friend_id")
		return
	}
	var body setRemarkBody
	if err := c.BindAndValidate(&body); err != nil {
		middleware.Error(ctx, c, errcode.InvalidParam, err.Error())
		return
	}
	resp, err := h.cli.SetRemark(ctx, userID, friendID, body.Remark)
	if err != nil {
		middleware.Error(ctx, c, errcode.InternalError, err.Error())
		return
	}
	middleware.Success(ctx, c, resp)
}

// BlockUser 拉黑用户。
type blockBody struct {
	BlockedID int64 `json:"blocked_id" vd:"$ > 0"`
}

func (h *FriendHandler) BlockUser(ctx context.Context, c *app.RequestContext) {
	userID := c.GetInt64("user_id")
	var body blockBody
	if err := c.BindAndValidate(&body); err != nil {
		middleware.Error(ctx, c, errcode.InvalidParam, err.Error())
		return
	}
	resp, err := h.cli.BlockUser(ctx, userID, body.BlockedID)
	if err != nil {
		middleware.Error(ctx, c, errcode.InternalError, err.Error())
		return
	}
	middleware.Success(ctx, c, resp)
}

// UnblockUser 取消拉黑。
func (h *FriendHandler) UnblockUser(ctx context.Context, c *app.RequestContext) {
	userID := c.GetInt64("user_id")
	blockedIDStr := c.Param("blocked_id")
	blockedID, err := strconv.ParseInt(blockedIDStr, 10, 64)
	if err != nil {
		middleware.Error(ctx, c, errcode.InvalidParam, "invalid blocked_id")
		return
	}
	resp, err := h.cli.UnblockUser(ctx, userID, blockedID)
	if err != nil {
		middleware.Error(ctx, c, errcode.InternalError, err.Error())
		return
	}
	middleware.Success(ctx, c, resp)
}

// GetBlockList 获取黑名单列表。
func (h *FriendHandler) GetBlockList(ctx context.Context, c *app.RequestContext) {
	userID := c.GetInt64("user_id")
	resp, err := h.cli.GetBlockList(ctx, userID)
	if err != nil {
		middleware.Error(ctx, c, errcode.InternalError, err.Error())
		return
	}
	middleware.Success(ctx, c, resp)
}
