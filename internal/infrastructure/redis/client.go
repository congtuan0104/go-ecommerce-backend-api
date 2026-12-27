package redis

import (
	"context"
	"fmt"

	"github.com/congtuan0104/go-ecommerce-backend-api/pkg/setting"
	"github.com/redis/go-redis/v9"
	"time"
)

func Open(ctx context.Context, redisConfig setting.RedisSetting) (*redis.Client, error) {

	redisClient := redis.NewClient(&redis.Options{
		Addr:           fmt.Sprintf("%s:%d", redisConfig.Host, redisConfig.Port),
		Password:       redisConfig.Password, // no password set
		DB:             redisConfig.Database, // use default DB
		PoolSize:       redisConfig.PoolSize,
		MaxActiveConns: redisConfig.MaxActiveConns,
		MinIdleConns:   redisConfig.MinIdleConns,
	})
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	if err := redisClient.Ping(ctx).Err(); err != nil {
		redisClient.Close()
		return nil, fmt.Errorf("redis ping: %w", err)
	}
	return redisClient, nil
}
