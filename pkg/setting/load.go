package setting

import (
	"fmt"

	"github.com/spf13/viper"
)

// đọc và validate configuration từ file YAML
func Load(path string) (Config, error) {
	var cfg Config
	v := viper.New()
	v.SetConfigFile(path)
	if err := v.ReadInConfig(); err != nil {
		return cfg, fmt.Errorf("Lỗi đọc cấu hình: %w", err)
	}
	if err := v.Unmarshal(&cfg); err != nil {
		return cfg, err
	}
	if cfg.Server.Port < 1 || cfg.Server.Port > 65535 {
		return cfg, fmt.Errorf("Lỗi cấu hình: Port không hợp lệ %d", cfg.Server.Port)
	}
	return cfg, nil
}
