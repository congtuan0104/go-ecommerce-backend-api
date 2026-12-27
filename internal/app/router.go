package app

import (
	"github.com/congtuan0104/go-ecommerce-backend-api/internal/modules/product"
	"github.com/congtuan0104/go-ecommerce-backend-api/internal/modules/user"
	"github.com/congtuan0104/go-ecommerce-backend-api/internal/modules/user/handler"
	"github.com/congtuan0104/go-ecommerce-backend-api/internal/modules/user/repository"
	"github.com/congtuan0104/go-ecommerce-backend-api/internal/modules/user/service"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func InitRouter(db *gorm.DB) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	if gin.IsDebugging() {
		r.Use(gin.Logger())
	}
	api := r.Group("/api/v1")
	api.GET("/health-check", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })
	users := service.New(repository.New(db))
	user.RegisterRoutes(api, handler.NewUserHandler(users))
	product.RegisterRoutes(api)
	return r
}
