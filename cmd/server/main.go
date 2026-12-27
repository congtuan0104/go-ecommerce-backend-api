package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/congtuan0104/go-ecommerce-backend-api/internal/app"
	"github.com/congtuan0104/go-ecommerce-backend-api/pkg/setting"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	path := flag.String("config", "config/local.yaml", "YAML configuration file")
	flag.Parse()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	cfg, err := setting.Load(*path)
	if err != nil {
		return err
	}
	server, err := app.Bootstrap(ctx, cfg)
	if err != nil {
		return err
	}
	return errors.Join(server.Run(ctx), server.Close())
}
