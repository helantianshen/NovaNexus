//go:build wireinject
// +build wireinject

package main

import (
	"github.com/google/wire"
	"github.com/jmoiron/sqlx"

	"github.com/novanexus/novanexus/internal/group/handler"
	"github.com/novanexus/novanexus/internal/group/repo"
	"github.com/novanexus/novanexus/internal/group/service"
)

func InitGroup(db *sqlx.DB, userClient service.UserClient) *handler.GroupHandler {
	wire.Build(repo.ProviderSet, service.ProviderSet, handler.ProviderSet)
	return nil
}
