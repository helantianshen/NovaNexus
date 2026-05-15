package rpc

import (
	"context"
	"fmt"
	"time"

	"github.com/cloudwego/kitex/client"
	"github.com/cloudwego/kitex/client/callopt"
	"github.com/cloudwego/kitex/pkg/circuitbreak"
	"github.com/cloudwego/kitex/pkg/discovery"
	"github.com/cloudwego/kitex/pkg/rpcinfo"
	userpb "github.com/novanexus/novanexus/kitex_gen/user"
	"github.com/novanexus/novanexus/kitex_gen/user/userservice"
)

// UserClient wraps the Kitex user service client.
type UserClient struct {
	cli userservice.Client
}

// NewUserClient creates a Kitex client for the User service with service discovery and circuit breaker.
func NewUserClient(r discovery.Resolver) (*UserClient, error) {
	cbs := circuitbreak.NewCBSuite(func(ri rpcinfo.RPCInfo) string {
		return ri.To().ServiceName()
	})
	cli, err := userservice.NewClient("user",
		client.WithResolver(r),
		client.WithCircuitBreaker(cbs),
		client.WithRPCTimeout(3*time.Second),
	)
	if err != nil {
		return nil, fmt.Errorf("create user client: %w", err)
	}
	return &UserClient{cli: cli}, nil
}

func (c *UserClient) Register(ctx context.Context, username, password, nickname, email, phone string) (*userpb.RegisterResponse, error) {
	req := &userpb.RegisterRequest{
		Username: username,
		Password: password,
		Nickname: nickname,
	}
	if email != "" {
		req.Email = &email
	}
	if phone != "" {
		req.Phone = &phone
	}
	return c.cli.Register(ctx, req)
}

func (c *UserClient) Login(ctx context.Context, username, password string) (*userpb.LoginResponse, error) {
	return c.cli.Login(ctx, &userpb.LoginRequest{
		Username: username,
		Password: password,
	})
}

func (c *UserClient) GetUser(ctx context.Context, userID int64) (*userpb.GetUserResponse, error) {
	return c.cli.GetUser(ctx, &userpb.GetUserRequest{
		UserId: userID,
	}, callopt.WithRPCTimeout(1*time.Second))
}

func (c *UserClient) UpdateUser(ctx context.Context, userID int64, nickname, avatar, email, phone *string, gender *int32) (*userpb.UpdateUserResponse, error) {
	return c.cli.UpdateUser(ctx, &userpb.UpdateUserRequest{
		UserId:   userID,
		Nickname: nickname,
		Avatar:   avatar,
		Email:    email,
		Phone:    phone,
		Gender:   gender,
	})
}

func (c *UserClient) RefreshToken(ctx context.Context, refreshToken string) (*userpb.RefreshTokenResponse, error) {
	return c.cli.RefreshToken(ctx, &userpb.RefreshTokenRequest{
		RefreshToken: refreshToken,
	})
}
