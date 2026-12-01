package redis

import (
	"crypto/tls"
	"os"
	"strings"
	"wakaf/config"
	"wakaf/pkg/helper"

	"github.com/go-redis/redis/v8"
)

var log = helper.Logger()

// InitRedis connects to a Redis-compatible server. Managed providers such as
// Upstash require both a password and TLS on their standard Redis (TCP)
// endpoint -- without TLS the handshake is rejected outright, so
// REDIS_TLS defaults to enabled unless explicitly turned off (e.g. "false"
// for a local Redis during development, which normally has neither
// authentication nor TLS).
func InitRedis(config *config.AppConfig) redis.Client {
	opts := &redis.Options{
		Addr:     config.REDIS_HOST + ":" + config.REDIS_PORT,
		Password: os.Getenv("REDIS_PASSWORD"),
		DB:       0,
	}

	if !strings.EqualFold(os.Getenv("REDIS_TLS"), "false") {
		opts.TLSConfig = &tls.Config{
			ServerName: config.REDIS_HOST,
		}
	}

	redisClient := redis.NewClient(opts)
	return *redisClient
}
