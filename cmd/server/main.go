package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	migrate "github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"

	"github.com/example/subscription-service/internal/config"
	"github.com/example/subscription-service/internal/db"
	httpapi "github.com/example/subscription-service/internal/http"
	"github.com/example/subscription-service/internal/logger"
)

func main() {
	cfg, err := config.LoadFromEnv()
	if err != nil {
		log.Fatalf("config load: %v", err)
	}

	l, err := logger.New(cfg.LogLevel)
	if err != nil {
		log.Fatalf("init logger: %v", err)
	}
	defer l.Sync()

	pool, err := db.New(cfg.DatabaseURL)
	if err != nil {
		l.Sugar().Fatalf("db connect: %v", err)
	}
	defer pool.Close()

	// Автозапуск миграций
	m, err := migrate.New("file://./migrations", cfg.DatabaseURL)
	if err == nil {
		if err := m.Up(); err != nil && err != migrate.ErrNoChange {
			l.Sugar().Fatalf("migrations failed: %v", err)
		} else {
			l.Sugar().Info("migrations applied")
		}
	} else {
		l.Sugar().Warnf("migrate init: %v", err)
	}

	router := httpapi.NewRouter(pool, l.Sugar())

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Port),
		Handler: router,
	}

	go func() {
		l.Sugar().Infof("listening on %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			l.Sugar().Fatalf("server failed: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		l.Sugar().Fatalf("shutdown failed: %v", err)
	}
	l.Sugar().Info("server stopped")
}
