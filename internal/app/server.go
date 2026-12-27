package app

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	"go.uber.org/zap"
)

func (a *Application) Run(ctx context.Context) error {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", a.config.Server.Port))
	if err != nil {
		return err
	}
	a.logger.Info("HTTP server listening", zap.String("address", listener.Addr().String()))
	return serve(ctx, listener, a.router)
}

func serve(ctx context.Context, l net.Listener, h http.Handler) error {
	srv := &http.Server{Handler: h, ReadHeaderTimeout: 5 * time.Second, IdleTimeout: time.Minute}
	done := make(chan error, 1)
	go func() { done <- srv.Serve(l) }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		timeout, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		err := srv.Shutdown(timeout)
		if err != nil {
			err = errors.Join(err, srv.Close())
		}
		if result := <-done; !errors.Is(result, http.ErrServerClosed) {
			return errors.Join(err, result)
		}
		return err
	}
}
