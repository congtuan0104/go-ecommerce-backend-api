package initialize

import (
	"github.com/congtuan0104/go-ecommerce-backend-api/global"
	"github.com/congtuan0104/go-ecommerce-backend-api/internal/routers"
	"github.com/gin-gonic/gin"
)

func InitRouter() *gin.Engine {
	var router *gin.Engine
	if global.Config.Server.Mode == "dev" {
		gin.SetMode(gin.DebugMode)
		gin.ForceConsoleColor()
		router = gin.Default()
	} else {
		gin.SetMode(gin.ReleaseMode)
		router = gin.New()
		router.Use(gin.Recovery())
	}

	managerRouter := routers.RouterGroupApp.Manager
	userRouter := routers.RouterGroupApp.User

	MainGroup := router.Group("/api/v1")
	{
		MainGroup.GET("/health-check", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })
	}
	{
		userRouter.InitUserRouter(MainGroup)
		userRouter.InitProductRouter(MainGroup)
	}
	{
		managerRouter.InitAdminRoute(MainGroup)
		managerRouter.InitUserRoute(MainGroup)
	}

	return router
}
