package config

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

var Envs = initConfig()

func initConfig() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	config := &Config{
		App: appConfig{
			Port:         fmt.Sprintf(":%s", getEnv("APP_PORT", "4000")),
			Env:          getEnv("APP_ENV", "development"),
			Version:      getEnv("APP_VERSION", "0.0.0"),
			ReadTimeout:  getEnvAsDuration("APP_READ_TIMEOUT", 10*time.Second),
			WriteTimeout: getEnvAsDuration("APP_WRITE_TIMEOUT", 10*time.Second),
		},
		DB: dbConfig{
			URI:  getEnv("DB_URI", "mongodb://localhost"),
			Name: getEnv("DB_NAME", "chat-db"),
		},
		JWT: jwtConfig{
			AccessSecret:      getEnv("JWT_ACCESS_SECRET", "jwt_access_scret"),
			AccressExpiration: getEnvAsDuration("JWT_ACCESS_EXPIRATION", 5*time.Minute),
			RefreshSecret:     getEnv("JWT_REFRESH_SECRET", "jwt_access_scret"),
			RefreshExpiration: getEnvAsDuration("JWT_REFRESH_EXPIRATION", 5*time.Minute),
		},
		Limiter: limiterConfig{
			RateLimit:       getEnvAsInt("LIMITER_RATE_LIMIT", 10),
			RateLimitWindow: getEnvAsDuration("LIMITER_RATE_LIMIT_WINDOW", time.Minute),
		},
		Redis: redisConfig{
			URL: getEnv("REDIS_URL", "redis://localhost:6379"),
		},
		WS: wsConfig{
			Port: getEnv("WS_PORT", "8081"),
		},
	}

	fmt.Println(config)
	return config
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	valueStr := getEnv(key, "")
	if value, err := strconv.Atoi(valueStr); err == nil {
		return value
	}
	return defaultValue
}

func getEnvAsDuration(key string, defaultValue time.Duration) time.Duration {
	valueStr := getEnv(key, "")
	if value, err := time.ParseDuration(valueStr); err == nil {
		return value
	}
	return defaultValue
}
