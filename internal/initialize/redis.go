package initialize

import (
	"context"
	"fmt"

	"github.com/congtuan0104/go-ecommerce-backend-api/global"
	"github.com/redis/go-redis/v9"
	"time"
)

func InitRedis() error {
	redisConfig := global.Config.Redis

	redisClient := redis.NewClient(&redis.Options{
		Addr:           fmt.Sprintf("%s:%d", redisConfig.Host, redisConfig.Port),
		Password:       redisConfig.Password, // no password set
		DB:             redisConfig.Database, // use default DB
		PoolSize:       redisConfig.PoolSize,
		MaxActiveConns: redisConfig.MaxActiveConns,
		MinIdleConns:   redisConfig.MinIdleConns,
	})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := redisClient.Ping(ctx).Err(); err != nil {
		redisClient.Close()
		return fmt.Errorf("redis ping: %w", err)
	}
	global.Redis = redisClient
	return nil
}
