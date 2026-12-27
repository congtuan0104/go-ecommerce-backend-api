package global

import (
	"github.com/congtuan0104/go-ecommerce-backend-api/pkg/logger"
	"github.com/congtuan0104/go-ecommerce-backend-api/pkg/setting"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

var (
	Config   setting.Config
	Logger   *logger.LoggerZap
	Database *gorm.DB
	Redis    *redis.Client
)
