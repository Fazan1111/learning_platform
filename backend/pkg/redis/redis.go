package redis

import (
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

// Open configures a Redis client with bounded I/O.
func Open(dsn string) (*redis.Client, error) {
	options, err := redis.ParseURL(dsn)
	if err != nil {
		return nil, errors.New("invalid REDIS_URL")
	}

	options.DialTimeout = 2 * time.Second
	options.ReadTimeout = time.Second
	options.WriteTimeout = time.Second
	options.ContextTimeoutEnabled = true
	options.MaxRetries = -1
	options.PoolSize = 10

	return redis.NewClient(options), nil
}
