package config

type Log struct {
	Level      string `yaml:"level"`      // debug, info, warn, error, fatal, panic
	Path       string `yaml:"path"`       // Log file path
	AlsoStdout bool   `yaml:"alsoStdout"` // Whether to output to the standard output simultaneously
	JSONFormat bool   `yaml:"jsonFormat"` // Whether to use the JSON format
	MaxSize    int    `yaml:"maxSize"`    // Maximum file size (MB)
	MaxBackups int    `yaml:"maxBackups"` // Maximum number of backup files
	MaxAge     int    `yaml:"maxAge"`     // Maximum storage days
	Compress   bool   `yaml:"compress"`   // Whether to compress the backup file
}

func LoadLog() *Log {
	return &Log{
		Level:      getEnv("LOG_LEVEL", "debug"),
		Path:       getEnv("LOG_PATH", "./logs/app.log"),
		AlsoStdout: getEnvBool("LOG_ALSO_STDOUT", true),
		JSONFormat: getEnvBool("LOG_JSON_FORMAT", true),
		MaxSize:    getEnvInt("LOG_MAX_SIZE", 100),
		MaxBackups: getEnvInt("LOG_MAX_BACKUPS", 7),
		MaxAge:     getEnvInt("LOG_MAX_AGE", 30),
		Compress:   getEnvBool("LOG_COMPRESS", true),
	}
}
