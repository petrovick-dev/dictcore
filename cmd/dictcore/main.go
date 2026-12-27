// Package main runs the dictcore HTTP service.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/petrovick-dev/dictcore/car"
	"github.com/petrovick-dev/dictcore/internal/config"
	"github.com/petrovick-dev/dictcore/internal/httpapi"
	mysqlpersistence "github.com/petrovick-dev/dictcore/internal/persistence/mysql"
	pixlogger "github.com/petrovick-dev/pix-logger"
)

// version is injected from the Git tag or revision at build time.
var version = "dev"

func main() {
	if len(os.Args) != 2 {
		log.Fatalf("usage: %s <config.json>", os.Args[0])
	}
	cfg, err := config.Load(os.Args[1])
	if err != nil {
		log.Fatalf("cannot load configuration: %v", err)
	}
	if err := run(cfg); err != nil {
		log.Fatal(err)
	}
}

func run(cfg config.Config) error {
	logger, err := newLogger(cfg.Logger)
	if err != nil {
		return err
	}
	defer func() { _ = logger.Close(context.Background()) }()
	_ = logger.Info("dictcore starting")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	pools, err := mysqlpersistence.Open(ctx, cfg.MySQL)
	if err != nil {
		return err
	}
	defer pools.Close()
	if err := pools.ApplyMigrations(ctx); err != nil {
		return fmt.Errorf("cannot apply MySQL migrations: %w", err)
	}

	repository := mysqlpersistence.NewRepository(pools)
	service := car.NewService(repository)
	address := ":" + strconv.Itoa(cfg.HTTP.Port)
	server := &http.Server{Addr: address, Handler: httpapi.NewWithLogger(service, logger)}
	log.Printf("dictcore listening on %s", address)
	return serve(server, logger)
}

func newLogger(cfg config.LoggerConfig) (*pixlogger.Logger, error) {
	level, err := parseLogLevel(cfg.Level)
	if err != nil {
		return nil, err
	}
	return pixlogger.New(pixlogger.Config{
		ProjectName: "dictcore",
		Version:     version,
		Level:       level,
		Output:      os.Stdout,
	})
}

func parseLogLevel(value string) (pixlogger.Level, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "trace":
		return pixlogger.TraceLevel, nil
	case "debug":
		return pixlogger.DebugLevel, nil
	case "info":
		return pixlogger.InfoLevel, nil
	case "warn", "warning":
		return pixlogger.WarnLevel, nil
	case "error":
		return pixlogger.ErrorLevel, nil
	case "critical":
		return pixlogger.CriticalLevel, nil
	case "fatal":
		return pixlogger.FatalLevel, nil
	default:
		return 0, fmt.Errorf("invalid logger.level %q", value)
	}
}

func serve(server *http.Server, logger *pixlogger.Logger) error {
	serverErrors := make(chan error, 1)
	go func() { serverErrors <- server.ListenAndServe() }()

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(signals)

	select {
	case err := <-serverErrors:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-signals:
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			return err
		}
		return logger.Close(ctx)
	}
}
