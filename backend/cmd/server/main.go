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
	"errors"
	"github.com/joho/godotenv"
	"github.com/tusharsoni3/drivepool/backend/internal/api"
	"github.com/tusharsoni3/drivepool/backend/internal/db"
	"github.com/tusharsoni3/drivepool/backend/internal/config"	
)

func main() {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
    log.Printf("load .env: %v", err)
}
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

// run holds the real startup logic and returns an error instead of exiting,
// so main() has exactly one place that decides to quit.
func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	// ctx is cancelled when the user presses Ctrl+C or the OS sends SIGTERM.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("connect database: %w", err)
	}
	defer pool.Close() // runs after Shutdown below, once no requests are in flight

	srv := &http.Server{
		Addr:              cfg.Addr(),
		Handler:           api.NewRouter(pool),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// Run the server in a goroutine so we can wait for a shutdown signal below.
	serverErr := make(chan error, 1)
	go func() {
		log.Printf("server listening on %s", srv.Addr)
		serverErr <- srv.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		return err
	case <-ctx.Done():
		log.Println("shutting down...")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}