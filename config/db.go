package config

type DB struct {
	User     string
	Password string
	Host     string
	Port     string
	Database string
	Params   string
}

// LoadDB @Description:load DB environment variables
// @return *DB
func LoadDB() *DB {
	return &DB{
		User:     getEnv("DB_USER", "app_user"),
		Password: getEnv("DB_PASSWORD", "password"),
		Host:     getEnv("DB_HOST", "localhost"),
		Port:     getEnv("DB_PORT", "3306"),
		Database: getEnv("DB_DATABASE", "database"),
		Params:   getEnv("DB_PARAMS", "charset=utf8mb4&parseTime=True&loc=Local"),
	}
}
