//go:build wireinject
// +build wireinject

package main

import (
	"github.com/google/wire"
	"github.com/redis/go-redis/v9"

	"github.com/novanexus/novanexus/internal/presence/handler"
	"github.com/novanexus/novanexus/internal/presence/repo"
	"github.com/novanexus/novanexus/internal/presence/service"
)

func InitPresence(rdb *redis.Client) *handler.PresenceHandler {
	wire.Build(repo.ProviderSet, service.ProviderSet, handler.ProviderSet)
	return nil
}
