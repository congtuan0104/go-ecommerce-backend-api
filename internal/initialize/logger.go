package initialize

import (
	"github.com/congtuan0104/go-ecommerce-backend-api/global"
	"github.com/congtuan0104/go-ecommerce-backend-api/pkg/logger"
)

func InitLogger() {
	// gắn logger instance vào global.Logger
	global.Logger = logger.NewLogger(global.Config.Logger)
}
