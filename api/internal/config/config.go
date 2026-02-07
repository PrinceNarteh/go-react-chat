// Package config
package config

import "time"

type Config struct {
	App     appConfig
	DB      dbConfig
	JWT     jwtConfig
	Limiter limiterConfig
	Redis   redisConfig
	WS      wsConfig
}

type appConfig struct {
	Env          string
	Port         string
	Version      string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

type dbConfig struct {
	URI  string
	Name string
}

type jwtConfig struct {
	AccessSecret      string
	AccressExpiration time.Duration
	RefreshSecret     string
	RefreshExpiration time.Duration
}

type limiterConfig struct {
	RateLimit       int
	RateLimitWindow time.Duration
}

type redisConfig struct {
	URL string
}

type wsConfig struct {
	Port string
}
