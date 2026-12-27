package postgres

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"time"

	"github.com/congtuan0104/go-ecommerce-backend-api/pkg/setting"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Open(ctx context.Context, c setting.DatabaseSetting) (*gorm.DB, error) {
	u := url.URL{Scheme: "postgres", User: url.UserPassword(c.Username, c.Password), Host: net.JoinHostPort(c.Host, strconv.Itoa(c.Port)), Path: "/" + c.Database, RawQuery: "sslmode=" + url.QueryEscape(c.SslMode) + "&TimeZone=" + url.QueryEscape(c.Timezone) + "&connect_timeout=5"}
	db, err := gorm.Open(postgres.Open(u.String()), &gorm.Config{DisableAutomaticPing: true})
	if err != nil {
		return nil, err
	}
	pool, err := db.DB()
	if err != nil {
		return nil, err
	}
	pool.SetMaxIdleConns(c.MaxIdleConns)
	pool.SetMaxOpenConns(c.MaxOpenConns)
	pool.SetConnMaxLifetime(time.Duration(c.ConnMaxLifetime) * time.Second)
	pool.SetConnMaxIdleTime(time.Duration(c.ConnMaxIdleTime) * time.Second)
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := pool.PingContext(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("postgres ping: %w", err)
	}
	return db, nil
}
