package app

import (
	"context"
	"errors"

	"github.com/congtuan0104/go-ecommerce-backend-api/internal/infrastructure/postgres"
	cache "github.com/congtuan0104/go-ecommerce-backend-api/internal/infrastructure/redis"
	"github.com/congtuan0104/go-ecommerce-backend-api/pkg/logger"
	"github.com/congtuan0104/go-ecommerce-backend-api/pkg/setting"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type Application struct {
	config setting.Config
	logger *logger.LoggerZap
	db     *gorm.DB
	redis  *redis.Client
	router *gin.Engine
}

func Bootstrap(ctx context.Context, c setting.Config) (*Application, error) {
	db, err := postgres.Open(ctx, c.Database)
	if err != nil {
		return nil, err
	}
	client, err := cache.Open(ctx, c.Redis)
	if err != nil {
		pool, _ := db.DB()
		return nil, errors.Join(err, pool.Close())
	}
	if c.Server.Mode != "dev" {
		gin.SetMode(gin.ReleaseMode)
	}
	return &Application{config: c, logger: logger.NewLogger(c.Logger), db: db, redis: client, router: newRouter(db)}, nil
}

func (a *Application) Close() error {
	pool, err := a.db.DB()
	if err == nil {
		err = pool.Close()
	}
	return errors.Join(err, a.redis.Close())
}
