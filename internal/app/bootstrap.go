package app

import (
	"context"
	"errors"
	"fmt"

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

func Bootstrap(ctx context.Context, configPath string) (_ *Application, err error) {
	// 1. Load configuration
	cfg, err := setting.Load(configPath)
	if err != nil {
		return nil, fmt.Errorf("load configuration: %w", err)
	}

	// 2. Initialize application instance
	app := &Application{
		config: cfg,
	}

	defer func() {
		// If an error occurs during bootstrap, close the application to release resources
		if err != nil {
			err = errors.Join(err, app.Close())
		}
	}()

	// 3. Initialize logger
	app.logger, err = logger.NewLogger(cfg.Logger)
	if err != nil {
		return nil, fmt.Errorf("[Bootstrap] Lỗi khởi tạo logger: %w", err)
	}

	// 4. Initialize database connection
	app.db, err = postgres.Open(ctx, cfg.Database)
	if err != nil {
		return nil, fmt.Errorf("[Bootstrap] Lỗi kết nối PostgreSQL: %w", err)
	}
	app.logger.Info("[Bootstrap] Kết nối PostgreSQL thành công")

	// 5. Initialize Redis connection
	app.redis, err = cache.Open(ctx, cfg.Redis)
	if err != nil {
		return nil, fmt.Errorf("[Bootstrap] Lỗi khởi tạo Redis: %w", err)
	}
	app.logger.Info("[Bootstrap] Kết nối Redis thành công")

	// 6. Set Gin mode based on configuration
	if cfg.Server.Mode != "dev" {
		gin.SetMode(gin.ReleaseMode)
	}

	// 7. Initialize router
	app.router = InitRouter(app.db, app.redis)

	app.logger.Info("[Bootstrap] Application initialized successfully")

	return app, nil
}

func (a *Application) Close() error {
	var errs []error
	if a.redis != nil {
		if err := a.redis.Close(); err != nil {
			errs = append(errs, fmt.Errorf("close redis: %w", err))
		}
	}
	if a.db != nil {
		pool, err := a.db.DB()
		if err == nil {
			err = pool.Close()
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("close postgres: %w", err))
		}
	}
	if a.logger != nil {
		if err := a.logger.Close(); err != nil {
			errs = append(errs, fmt.Errorf("close logger: %w", err))
		}
	}
	return errors.Join(errs...)
}
