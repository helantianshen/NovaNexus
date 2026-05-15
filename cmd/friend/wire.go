//go:build wireinject
// +build wireinject

package main

import (
	"github.com/google/wire"
	"github.com/jmoiron/sqlx"

	"github.com/novanexus/novanexus/internal/friend/handler"
	"github.com/novanexus/novanexus/internal/friend/repo"
	"github.com/novanexus/novanexus/internal/friend/service"
)

func InitFriend(db *sqlx.DB, userClient service.UserClient, presenceCli service.PresenceClient) *handler.FriendHandler {
	wire.Build(repo.ProviderSet, service.ProviderSet, handler.ProviderSet)
	return nil
}
