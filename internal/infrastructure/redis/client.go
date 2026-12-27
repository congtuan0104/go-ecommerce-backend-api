package redis

import (
	"context"
	"fmt"
	"net"
	"strconv"
	"time"

	"github.com/congtuan0104/go-ecommerce-backend-api/pkg/setting"
	"github.com/redis/go-redis/v9"
)

func Open(ctx context.Context, redisConfig setting.RedisSetting) (*redis.Client, error) {

	redisClient := redis.NewClient(&redis.Options{
		Addr:                  net.JoinHostPort(redisConfig.Host, strconv.Itoa(redisConfig.Port)),
		Password:              redisConfig.Password,
		DB:                    redisConfig.Database,
		PoolSize:              redisConfig.PoolSize,
		MaxActiveConns:        redisConfig.MaxActiveConns,
		MinIdleConns:          redisConfig.MinIdleConns,
		ContextTimeoutEnabled: true,
	})
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	if err := redisClient.Ping(ctx).Err(); err != nil {
		redisClient.Close()
		return nil, fmt.Errorf("redis ping: %w", err)
	}
	return redisClient, nil
}
