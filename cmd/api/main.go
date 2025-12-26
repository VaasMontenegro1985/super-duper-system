package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"super-duper-system-try-2/internal/config"
	"super-duper-system-try-2/internal/infrastructure/db"
	"super-duper-system-try-2/internal/logger"
	httpgin "super-duper-system-try-2/internal/presentation/http/gin"
)

func main() {
	cfg := config.MustLoad()
	log := logger.New(cfg.LogLevel, cfg.AppEnv)

	database := db.MustConnect(cfg.DB.DSN(), log)
	defer database.Close()

	router := httpgin.NewRouter(httpgin.RouterDeps{
		Config: cfg,
		Log:    log,
		DB:     database,
	})

	srv := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Info().Str("addr", srv.Addr).Msg("http server starting")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("http server failed")
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
	log.Info().Msg("http server stopped")
}


