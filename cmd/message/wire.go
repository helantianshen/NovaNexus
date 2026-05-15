//go:build wireinject
// +build wireinject

package main

import (
	"github.com/google/wire"
	"github.com/jmoiron/sqlx"
	"github.com/redis/go-redis/v9"

	"github.com/novanexus/novanexus/internal/message/handler"
	"github.com/novanexus/novanexus/internal/message/repo"
	"github.com/novanexus/novanexus/internal/message/service"
)

func InitMessage(db *sqlx.DB, rdb *redis.Client, blocker service.BlockChecker, mqPub service.MQPublisher) *handler.MessageHandler {
	wire.Build(repo.ProviderSet, service.ProviderSet, handler.ProviderSet)
	return nil
}
