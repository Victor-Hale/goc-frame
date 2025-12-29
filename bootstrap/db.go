package bootstrap

import (
	"fmt"
	"goc/config"
	goclog "goc/logs"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// initDB @Description:new db connection
// @param cfg
// @return *gorm.DB
// @return error
func initDB(db *config.DB) (*gorm.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?%s",
		db.User,
		db.Password,
		db.Host,
		db.Port,
		db.Database,
		db.Params)
	goclog.Infof("DNS: %s", dsn)

	connection, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		SkipDefaultTransaction: false,
		PrepareStmt:            true,
	})
	if err != nil {
		goclog.Errorf("Failed to connect database: %v", err)
		return nil, fmt.Errorf("failed to connect database: %w", err)
	}

	// connection test
	sqlDB, err := connection.DB()
	if err != nil {
		goclog.Errorf("Failed to get SQL DB: %v", err)
		return nil, fmt.Errorf("failed to get SQL DB: %w", err)
	}

	if err := sqlDB.Ping(); err != nil {
		goclog.Errorf("Failed to ping database: %v", err)
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	goclog.Info("Database connection established successfully")

	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(10)

	return connection, nil
}
