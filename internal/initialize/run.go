package initialize

import (
	"fmt"
	"github.com/congtuan0104/go-ecommerce-backend-api/global"
)

func Run() error {
	LoadConfig()
	InitLogger()
	InitDatabase()
	db, err := global.Database.DB()
	if err != nil {
		return err
	}
	defer db.Close()
	if err := InitRedis(); err != nil {
		return err
	}
	defer global.Redis.Close()
	return InitRouter().Run(fmt.Sprintf(":%d", global.Config.Server.Port))
}
