package handler

import (
	"context"
	"strconv"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/novanexus/novanexus/internal/gateway/rpc"
	"github.com/novanexus/novanexus/pkg/errcode"
	"github.com/novanexus/novanexus/pkg/middleware"
)

type UserHandler struct {
	cli *rpc.UserClient
}

func NewUserHandler(cli *rpc.UserClient) *UserHandler {
	return &UserHandler{cli: cli}
}

type registerBody struct {
	Username string `json:"username" vd:"len($) >= 4 && len($) <= 32"`
	Password string `json:"password" vd:"len($) >= 6 && len($) <= 64"`
	Nickname string `json:"nickname" vd:"len($) >= 1 && len($) <= 32"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
}

func (h *UserHandler) Register(ctx context.Context, c *app.RequestContext) {
	var body registerBody
	if err := c.BindAndValidate(&body); err != nil {
		middleware.Error(ctx, c, errcode.InvalidParam, err.Error())
		return
	}

	resp, err := h.cli.Register(ctx, body.Username, body.Password, body.Nickname, body.Email, body.Phone)
	if err != nil {
		middleware.Error(ctx, c, errcode.InternalError, err.Error())
		return
	}
	middleware.Success(ctx, c, resp)
}

type loginBody struct {
	Username string `json:"username" vd:"len($) >= 1"`
	Password string `json:"password" vd:"len($) >= 1"`
}

func (h *UserHandler) Login(ctx context.Context, c *app.RequestContext) {
	var body loginBody
	if err := c.BindAndValidate(&body); err != nil {
		middleware.Error(ctx, c, errcode.InvalidParam, err.Error())
		return
	}

	resp, err := h.cli.Login(ctx, body.Username, body.Password)
	if err != nil {
		middleware.Error(ctx, c, errcode.InternalError, err.Error())
		return
	}
	middleware.Success(ctx, c, resp)
}

func (h *UserHandler) GetUser(ctx context.Context, c *app.RequestContext) {
	userIDStr := c.Param("user_id")
	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		middleware.Error(ctx, c, errcode.InvalidParam, "invalid user_id")
		return
	}

	resp, err := h.cli.GetUser(ctx, userID)
	if err != nil {
		middleware.Error(ctx, c, errcode.InternalError, err.Error())
		return
	}
	middleware.Success(ctx, c, resp)
}

type updateUserBody struct {
	Nickname *string `json:"nickname"`
	Avatar   *string `json:"avatar"`
	Email    *string `json:"email"`
	Phone    *string `json:"phone"`
	Gender   *int32  `json:"gender"`
}

func (h *UserHandler) UpdateUser(ctx context.Context, c *app.RequestContext) {
	userID := c.GetInt64("user_id")

	var body updateUserBody
	if err := c.BindAndValidate(&body); err != nil {
		middleware.Error(ctx, c, errcode.InvalidParam, err.Error())
		return
	}

	resp, err := h.cli.UpdateUser(ctx, userID, body.Nickname, body.Avatar, body.Email, body.Phone, body.Gender)
	if err != nil {
		middleware.Error(ctx, c, errcode.InternalError, err.Error())
		return
	}
	middleware.Success(ctx, c, resp)
}

type refreshTokenBody struct {
	RefreshToken string `json:"refresh_token" vd:"len($) >= 1"`
}

func (h *UserHandler) RefreshToken(ctx context.Context, c *app.RequestContext) {
	var body refreshTokenBody
	if err := c.BindAndValidate(&body); err != nil {
		middleware.Error(ctx, c, errcode.InvalidParam, err.Error())
		return
	}

	resp, err := h.cli.RefreshToken(ctx, body.RefreshToken)
	if err != nil {
		middleware.Error(ctx, c, errcode.InternalError, err.Error())
		return
	}
	middleware.Success(ctx, c, resp)
}
