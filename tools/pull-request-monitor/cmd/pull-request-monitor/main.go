package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/phpDocumentor/pull-request-monitor/internal/config"
	"github.com/phpDocumentor/pull-request-monitor/internal/dashboard"
	"github.com/phpDocumentor/pull-request-monitor/internal/github"
	"github.com/phpDocumentor/pull-request-monitor/internal/monitor"
	"github.com/phpDocumentor/pull-request-monitor/internal/state"
)

func main() {
	configPath := flag.String("config", envOrDefault("CONFIG_FILE", "/config/config.toml"), "configuration file")
	once := flag.Bool("once", false, "run one scan and exit")
	flag.Parse()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	cfg, err := config.Load(*configPath)
	if err != nil {
		logger.Error("configuration failed", "error", err)
		os.Exit(1)
	}

	token, err := readToken()
	if err != nil {
		logger.Error("token failed", "error", err)
		os.Exit(1)
	}

	store, err := state.Open(cfg.DatabasePath)
	if err != nil {
		logger.Error("database failed", "error", err)
		os.Exit(1)
	}
	defer store.Close()

	client := github.NewClient(token)
	service := monitor.New(client, store, cfg, logger)
	server := &http.Server{Addr: cfg.DashboardAddress, Handler: dashboard.New(service).Handler()}
	go func() {
		logger.Info("dashboard listening", "address", cfg.DashboardAddress)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("dashboard stopped", "error", err)
		}
	}()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := service.Run(ctx, *once); err != nil {
		logger.Error("monitor stopped", "error", err)
		os.Exit(1)
	}
	shutdownContext, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = server.Shutdown(shutdownContext)
}

func readToken() (string, error) {
	if path := os.Getenv("GITHUB_TOKEN_FILE"); path != "" {
		contents, err := os.ReadFile(path)
		if err != nil {
			return "", err
		}
		if token := string(contents); token != "" {
			return trimSpace(token), nil
		}
	}
	if token := os.Getenv("GITHUB_TOKEN"); token != "" {
		return trimSpace(token), nil
	}
	return "", fmt.Errorf("GITHUB_TOKEN_FILE or GITHUB_TOKEN is required")
}

func trimSpace(value string) string {
	for len(value) > 0 && (value[0] == ' ' || value[0] == '\n' || value[0] == '\r' || value[0] == '\t') {
		value = value[1:]
	}
	for len(value) > 0 && (value[len(value)-1] == ' ' || value[len(value)-1] == '\n' || value[len(value)-1] == '\r' || value[len(value)-1] == '\t') {
		value = value[:len(value)-1]
	}
	return value
}

func envOrDefault(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}
