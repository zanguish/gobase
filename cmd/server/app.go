package main

import (
	"context"
	"errors"
	"fmt"
	"gobase/internal/config"
	"gobase/internal/conn"
	"gobase/internal/routes"
	"gobase/pkg/logger"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

type App struct {
	Config *config.Config
}

func Initialize() (*App, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}

	if err := logger.Init(cfg.Log); err != nil {
		return nil, err
	}

	err = conn.InitDB(cfg.DB)
	if err != nil {
		return nil, err
	}

	conn.InitDemo()

	return &App{
		Config: cfg,
	}, nil
}

func (app *App) Run() {
	logger.Sugar.Infof("Application started with config: %+v", app.Config)

	r := routes.SetupRouter(app.Config)
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%s", app.Config.App.AppPort),
		Handler: r,
	}

	go func() {
		logger.Sugar.Infof("Starting HTTP server on :%s", app.Config.App.AppPort)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Sugar.Fatalf("Failed to start HTTP server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Sugar.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Sugar.Fatal("Server forced to shutdown:", err)
	}

	logger.Sugar.Info("Server exiting")
}

func (app *App) Close() error {
	if err := conn.CloseDB(); err != nil {
		return fmt.Errorf("failed to close database: %v", err)
	}
	if err := logger.Close(); err != nil {
		return fmt.Errorf("failed to close logger: %v", err)
	}
	return nil
}
