//go:build wireinject
// +build wireinject

package di

import (
	"goc/bootstrap"
	"goc/config"
	"goc/internal/interfaces/http/router"

	"github.com/gin-gonic/gin"
	"github.com/google/wire"
)

type Application struct {
	Engine *gin.Engine
	Infra  *bootstrap.Infra
}

var (
	configSet = wire.NewSet(
		config.LoadApp,
		config.LoadDB,
		config.LoadLog,
	)

	dbSet = wire.NewSet(
		bootstrap.InitApp,
		bootstrap.ProvideDB,
	)

	// Router
	routerSet = wire.NewSet(
		router.NewRouter,
	)
)

func InitializeApp() (*Application, func(), error) {
	wire.Build(
		configSet,
		dbSet,
		routerSet,
		wire.Struct(new(Application), "*"),
	)
	return nil, nil, nil
}
