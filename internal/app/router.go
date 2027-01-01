package app

import (
	"context"
	"errors"
	"net/http"

	"github.com/congtuan0104/go-ecommerce-backend-api/internal/modules/product"
	"github.com/congtuan0104/go-ecommerce-backend-api/internal/modules/user"
	"github.com/congtuan0104/go-ecommerce-backend-api/internal/modules/user/handler"
	"github.com/congtuan0104/go-ecommerce-backend-api/internal/modules/user/repository"
	"github.com/congtuan0104/go-ecommerce-backend-api/internal/modules/user/service"
	"github.com/congtuan0104/go-ecommerce-backend-api/pkg/validation"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

func InitRouter(db *gorm.DB, cache *redis.Client) *gin.Engine {
	validation.InitValidator()

	r := gin.New()
	r.Use(gin.Recovery())
	if gin.IsDebugging() {
		r.Use(gin.Logger())
	}
	api := r.Group("/api/v1")
	api.GET("/health-check", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	api.GET("/ready-check", readinessHandler(
		func(ctx context.Context) error {
			if db == nil {
				return errors.New("postgres unavailable")
			}
			pool, err := db.DB()
			if err != nil {
				return err
			}
			return pool.PingContext(ctx)
		},
		func(ctx context.Context) error {
			if cache == nil {
				return errors.New("redis unavailable")
			}
			return cache.Ping(ctx).Err()
		},
	))

	userService := service.New(repository.New(db))
	user.RegisterRoutes(api, handler.NewUserHandler(userService))
	product.RegisterRoutes(api)
	return r
}
