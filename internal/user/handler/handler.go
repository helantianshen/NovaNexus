package handler

import (
	"context"
	"database/sql"
	"time"

	"github.com/novanexus/novanexus/internal/user/model"
	"github.com/novanexus/novanexus/internal/user/service"
	userpb "github.com/novanexus/novanexus/kitex_gen/user"
	"github.com/novanexus/novanexus/pkg/auth"
	"github.com/novanexus/novanexus/pkg/errcode"
)

var _ userpb.UserService = (*UserHandler)(nil)

type UserHandler struct {
	svc      *service.UserService
	tokenMgr *auth.TokenManager
}

func NewUserHandler(svc *service.UserService, tokenMgr *auth.TokenManager) *UserHandler {
	return &UserHandler{svc: svc, tokenMgr: tokenMgr}
}

func bizErr(err error) (int32, string) {
	if biz, ok := err.(*model.BizError); ok {
		return biz.Code, biz.Msg
	}
	return errcode.InternalError, errcode.Msg(errcode.InternalError)
}

func (h *UserHandler) Register(ctx context.Context, req *userpb.RegisterRequest) (*userpb.RegisterResponse, error) {
	resp := &userpb.RegisterResponse{Base: &userpb.BaseResp{}}
	user, err := h.svc.Register(ctx, req.Username, req.Password, req.Nickname, req.GetEmail(), req.GetPhone())
	if err != nil {
		resp.Base.Code, resp.Base.Msg = bizErr(err)
		return resp, nil
	}
	resp.UserId = &user.ID
	return resp, nil
}

func (h *UserHandler) Login(ctx context.Context, req *userpb.LoginRequest) (*userpb.LoginResponse, error) {
	resp := &userpb.LoginResponse{Base: &userpb.BaseResp{}}
	user, err := h.svc.Login(ctx, req.Username, req.Password)
	if err != nil {
		resp.Base.Code, resp.Base.Msg = bizErr(err)
		return resp, nil
	}

	token, err := h.tokenMgr.GenerateAccessToken(user.ID, user.Username)
	if err != nil {
		resp.Base.Code = errcode.InternalError
		resp.Base.Msg = errcode.Msg(errcode.InternalError)
		return resp, nil
	}

	refresh, err := h.tokenMgr.GenerateRefreshToken()
	if err != nil {
		resp.Base.Code = errcode.InternalError
		resp.Base.Msg = errcode.Msg(errcode.InternalError)
		return resp, nil
	}

	if err := h.svc.SaveRefreshToken(ctx, user.ID, refresh, time.Now().Add(h.tokenMgr.RefreshExpire())); err != nil {
		resp.Base.Code = errcode.InternalError
		resp.Base.Msg = errcode.Msg(errcode.InternalError)
		return resp, nil
	}

	resp.Token = &token
	resp.RefreshToken = &refresh
	resp.User = modelToInfo(user)
	return resp, nil
}

func (h *UserHandler) GetUser(ctx context.Context, req *userpb.GetUserRequest) (*userpb.GetUserResponse, error) {
	resp := &userpb.GetUserResponse{Base: &userpb.BaseResp{}}
	user, err := h.svc.GetUser(ctx, req.UserId)
	if err != nil {
		resp.Base.Code, resp.Base.Msg = bizErr(err)
		return resp, nil
	}
	resp.User = modelToInfo(user)
	return resp, nil
}

func (h *UserHandler) UpdateUser(ctx context.Context, req *userpb.UpdateUserRequest) (*userpb.UpdateUserResponse, error) {
	resp := &userpb.UpdateUserResponse{Base: &userpb.BaseResp{}}

	var nickname, avatar, email, phone *string
	var gender *int32
	if req.IsSetNickname() {
		nickname = req.Nickname
	}
	if req.IsSetAvatar() {
		avatar = req.Avatar
	}
	if req.IsSetEmail() {
		email = req.Email
	}
	if req.IsSetPhone() {
		phone = req.Phone
	}
	if req.IsSetGender() {
		gender = req.Gender
	}

	user, err := h.svc.UpdateUser(ctx, req.UserId, nickname, avatar, email, phone, gender)
	if err != nil {
		resp.Base.Code, resp.Base.Msg = bizErr(err)
		return resp, nil
	}
	resp.User = modelToInfo(user)
	return resp, nil
}

func (h *UserHandler) RefreshToken(ctx context.Context, req *userpb.RefreshTokenRequest) (*userpb.RefreshTokenResponse, error) {
	resp := &userpb.RefreshTokenResponse{Base: &userpb.BaseResp{}}

	rt, err := h.svc.FindRefreshToken(ctx, req.RefreshToken)
	if err != nil {
		if err == sql.ErrNoRows {
			resp.Base.Code = errcode.TokenExpired
			resp.Base.Msg = errcode.Msg(errcode.TokenExpired)
			return resp, nil
		}
		resp.Base.Code = errcode.InternalError
		resp.Base.Msg = errcode.Msg(errcode.InternalError)
		return resp, nil
	}

	if time.Now().After(rt.ExpiresAt) {
		_ = h.svc.DeleteRefreshToken(ctx, req.RefreshToken)
		resp.Base.Code = errcode.TokenExpired
		resp.Base.Msg = errcode.Msg(errcode.TokenExpired)
		return resp, nil
	}

	user, err := h.svc.GetUser(ctx, rt.UserID)
	if err != nil {
		resp.Base.Code = errcode.InternalError
		resp.Base.Msg = errcode.Msg(errcode.InternalError)
		return resp, nil
	}

	newToken, err := h.tokenMgr.GenerateAccessToken(user.ID, user.Username)
	if err != nil {
		resp.Base.Code = errcode.InternalError
		resp.Base.Msg = errcode.Msg(errcode.InternalError)
		return resp, nil
	}

	newRefresh, err := h.tokenMgr.GenerateRefreshToken()
	if err != nil {
		resp.Base.Code = errcode.InternalError
		resp.Base.Msg = errcode.Msg(errcode.InternalError)
		return resp, nil
	}

	_ = h.svc.DeleteRefreshToken(ctx, req.RefreshToken)
	_ = h.svc.SaveRefreshToken(ctx, user.ID, newRefresh, time.Now().Add(h.tokenMgr.RefreshExpire()))

	resp.Token = &newToken
	resp.RefreshToken = &newRefresh
	return resp, nil
}

func (h *UserHandler) BatchGetUserInfo(ctx context.Context, req *userpb.BatchGetUserInfoRequest) (*userpb.BatchGetUserInfoResponse, error) {
	resp := &userpb.BatchGetUserInfoResponse{Base: &userpb.BaseResp{}}
	users, err := h.svc.BatchGetUserInfo(ctx, req.GetUserIds())
	if err != nil {
		resp.Base.Code = errcode.InternalError
		resp.Base.Msg = errcode.Msg(errcode.InternalError)
		return resp, nil
	}
	infos := make([]*userpb.UserInfo, len(users))
	for i, u := range users {
		infos[i] = modelToInfo(u)
	}
	resp.Users = infos
	return resp, nil
}

func modelToInfo(u *model.User) *userpb.UserInfo {
	return &userpb.UserInfo{
		UserId:    u.ID,
		Username:  u.Username,
		Nickname:  u.Nickname,
		Avatar:    u.Avatar,
		Email:     u.Email,
		Phone:     u.Phone,
		Gender:    u.Gender,
		CreatedAt: u.CreatedAt.Format(time.RFC3339),
		UpdatedAt: u.UpdatedAt.Format(time.RFC3339),
	}
}
