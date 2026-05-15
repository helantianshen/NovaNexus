//go:build wireinject
// +build wireinject

package main

import (
	"github.com/google/wire"
	"github.com/cloudwego/kitex/pkg/discovery"
	"github.com/redis/go-redis/v9"

	"github.com/novanexus/novanexus/internal/gateway/handler"
	"github.com/novanexus/novanexus/internal/gateway/rpc"
	gwWs "github.com/novanexus/novanexus/internal/gateway/ws"
	"github.com/novanexus/novanexus/pkg/auth"
)

// GatewayDeps 聚合 Gateway 所有 Wire 管理的依赖。
type GatewayDeps struct {
	UserCli     *rpc.UserClient
	MessageCli  *rpc.MessageClient
	FriendCli   *rpc.FriendClient
	GroupCli    *rpc.GroupClient
	PresenceCli *rpc.PresenceClient
	Hub         *gwWs.Hub

	UserHandler    *handler.UserHandler
	MessageHandler *handler.MessageHandler
	FriendHandler  *handler.FriendHandler
	GroupHandler   *handler.GroupHandler
	WsHandler      *handler.WsHandler
}

// InitGateway Wire 编译整个 Gateway 依赖树。
func InitGateway(
	resolver discovery.Resolver,
	rdb *redis.Client,
	tokenMgr *auth.TokenManager,
) (*GatewayDeps, error) {
	wire.Build(
		rpc.NewUserClient,
		rpc.NewMessageClient,
		rpc.NewFriendClient,
		rpc.NewGroupClient,
		rpc.NewPresenceClient,
		gwWs.NewHub,
		handler.NewUserHandler,
		handler.NewMessageHandler,
		handler.NewFriendHandler,
		handler.NewGroupHandler,
		handler.NewWsHandler,
		wire.Struct(new(GatewayDeps), "*"),
	)
	return nil, nil
}
