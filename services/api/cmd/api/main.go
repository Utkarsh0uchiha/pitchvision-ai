package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Utkarsh0uchiha/pitchvision-ai/services/api/internal/config"
	"github.com/Utkarsh0uchiha/pitchvision-ai/services/api/internal/server"
)

func run() error {

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()
	errCh := make(chan error, 1)

	cfg := config.Load()
	port := cfg.Port
	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      server.NewRouter(),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if err != nil && err != http.ErrServerClosed {
			return fmt.Errorf("server startup failure: %w", err)

		}

	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

		defer cancel()

		if err := srv.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("graceful shutdown failed: %w", err)
		}

	}

	return nil
}

func main() {

	if err := run(); err != nil {
		log.Fatal(err)
	}

}
