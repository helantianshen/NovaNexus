//go:build wireinject
// +build wireinject

package main

import (
	"github.com/google/wire"
	"github.com/jmoiron/sqlx"

	"github.com/novanexus/novanexus/internal/user/handler"
	"github.com/novanexus/novanexus/internal/user/repo"
	"github.com/novanexus/novanexus/internal/user/service"
	"github.com/novanexus/novanexus/pkg/auth"
)

func InitUser(db *sqlx.DB, tokenMgr *auth.TokenManager) *handler.UserHandler {
	wire.Build(repo.ProviderSet, service.ProviderSet, handler.ProviderSet)
	return nil
}
