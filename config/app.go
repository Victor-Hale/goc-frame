package config

import (
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// App @Description: App config with env
type App struct {
	Env         string
	HttpPort    string
	AppLanguage string
}

const (
	envFilePrefix = ".env."
	defaultEnv    = "development"
	baseEnv       = ".env"
)

// LoadApp @Description:Load service config
// @return *App
func LoadApp() *App {
	var err error

	//load .env
	err = godotenv.Load(baseEnv)
	if err != nil {
		log.Fatalf("Error loading ENV file: %v", err)
	}

	//load .env.{env}
	env := strings.ToLower(getEnv("APP_ENV", defaultEnv))
	envFile := envFilePrefix + env

	if _, err = os.Stat(envFile); err == nil {
		if err = godotenv.Load(envFile); err != nil {
			log.Printf("Warning: Failed to load %s: %v", envFile, err)
		}
	} else {
		log.Printf("No %s file found, using defaults", envFile)
	}

	return &App{
		Env:         env,
		HttpPort:    ":" + getEnv("HTTP_PORT", "8080"),
		AppLanguage: getEnv("APP_LANGUAGE", "zh"),
	}
}

// getEnv @Description:Get env value with all load env file
// @param key
// @param value
// @return string
func getEnv(key, value string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return value
}

func getEnvBool(key string, defaultVal bool) bool {
	val := getEnv(key, "")
	if val == "" {
		return defaultVal
	}
	b, err := strconv.ParseBool(val)
	if err != nil {
		return defaultVal
	}
	return b
}

func getEnvInt(key string, defaultVal int) int {
	val := getEnv(key, "")
	if val == "" {
		return defaultVal
	}
	i, err := strconv.Atoi(val)
	if err != nil {
		return defaultVal
	}
	return i
}
