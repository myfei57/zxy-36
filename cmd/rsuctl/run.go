package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// Run starts the console and the background workers until interrupted.
func Run(cfg Config) error {
	components, err := Wire(cfg.DataDir, cfg.Demo, cfg.DemoStart)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go components.Broadcast.Run(ctx, 500*time.Millisecond)
	go components.Relay.Run(ctx, time.Second)

	server := &http.Server{
		Addr:    cfg.Addr,
		Handler: components.Console.Handler(),
	}
	errCh := make(chan error, 1)
	go func() {
		fmt.Printf("v2xrsu console listening on %s (data=%s)\n", cfg.Addr, components.DataDir)
		if serveErr := server.ListenAndServe(); serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			errCh <- serveErr
		}
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return server.Shutdown(shutdownCtx)
	case serveErr := <-errCh:
		return serveErr
	}
}
