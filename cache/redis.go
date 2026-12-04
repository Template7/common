// Package cache connects to Redis.
package cache

import (
	"context"
	"time"

	"github.com/Template7/common/logger"
	"github.com/redis/go-redis/v9"
)

const (
	defaultTimeout = 3 // seconds
	pingTimeout    = 3 * time.Second
)

// New connects to the Redis at host ("host:port") and pings it. readTimeout and
// writeTimeout are in seconds; 0 means 3. It panics if Redis does not answer.
func New(host string, password string, readTimeout, writeTimeout int, log *logger.Logger) *redis.Client {
	log = log.WithContext(context.Background()).WithService("redisCore").With("host", host)

	if readTimeout <= 0 {
		readTimeout = defaultTimeout
	}
	if writeTimeout <= 0 {
		writeTimeout = defaultTimeout
	}

	c := redis.NewClient(&redis.Options{
		Addr:         host,
		Password:     password,
		ReadTimeout:  time.Duration(readTimeout) * time.Second,
		WriteTimeout: time.Duration(writeTimeout) * time.Second,
	})

	ctx, cancel := context.WithTimeout(context.Background(), pingTimeout)
	defer cancel()
	if err := c.Ping(ctx).Err(); err != nil {
		_ = c.Close()
		log.WithError(err).Panic("fail to ping redis")
	}
	log.Info("redis client initialized")
	return c
}
