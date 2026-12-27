package initialize

import (
	"fmt"

	"github.com/congtuan0104/go-ecommerce-backend-api/global"
	"github.com/spf13/viper"
)

/*
sử dụng viper đọc config từ file yaml -> lưu vào global.Config
*/
func LoadConfig() {
	viper := viper.New()
	viper.AddConfigPath("./config/")
	viper.SetConfigName("local")
	viper.SetConfigType("yaml")

	// read file config
	err := viper.ReadInConfig()
	if err != nil {
		panic(fmt.Errorf("Failed to read configuration %w `n", err))
	}

	err = viper.Unmarshal(&global.Config)
	if err != nil {
		panic(fmt.Errorf("Failed to read configuration %w `n", err))
	}
}
