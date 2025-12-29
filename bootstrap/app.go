package bootstrap

import (
	"goc/config"
	goclog "goc/logs"
	"goc/resource/lang"

	"gorm.io/gorm"
)

type Infra struct {
	DB        *gorm.DB
	AppConfig *config.App
	LogConfig *config.Log
}

// InitApp @Description:Initialize the technical infrastructure
// @param cfg
// @return *Infra
// @return func()
// @return error
func InitApp(appConfig *config.App, dbConfig *config.DB, logConfig *config.Log) (*Infra, func(), error) {
	// Load log config
	err := initLogger(logConfig)
	if err != nil {
		return nil, nil, err
	}
	goclog.Info("Initialize the log configuration successfully")

	// init language
	lang.Init(appConfig)
	goclog.Info("Initialize the language configuration successfully")

	// Load db config
	connection, err := initDB(dbConfig)
	if err != nil {
		return nil, nil, err
	}
	goclog.Info("Initialize the database configuration successfully")

	cleanup := func() {
		sqlDB, _ := connection.DB()
		_ = sqlDB.Close()
	}

	return &Infra{
		DB:        connection,
		AppConfig: appConfig,
		LogConfig: logConfig,
	}, cleanup, nil
}

// ProvideDB @Description:provide db with wire
// @param app
// @return *gorm.DB
func ProvideDB(infra *Infra) *gorm.DB {
	return infra.DB
}
