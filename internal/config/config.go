package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Port              string
	Env               string
	LeetCodeAPIURL    string
	LogLevel          string
	ReadTimeoutSecs   int
	WriteTimeoutSecs  int
}

func Load() *Config {
	godotenv.Load()

	return &Config{
		Port:             getEnv("PORT", "8080"),
		Env:              getEnv("ENV", "development"),
		LeetCodeAPIURL:   getEnv("LEETCODE_API_URL", "https://leetcode.com/graphql"),
		LogLevel:         getEnv("LOG_LEVEL", "info"),
		ReadTimeoutSecs:  getEnvInt("READ_TIMEOUT_SECS", 10),
		WriteTimeoutSecs: getEnvInt("WRITE_TIMEOUT_SECS", 10),
	}
}

func getEnv(key, defaultVal string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultVal
}

func getEnvInt(key string, defaultVal int) int {
	if value, exists := os.LookupEnv(key); exists {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultVal
}
