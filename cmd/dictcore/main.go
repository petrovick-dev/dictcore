// Package main runs the dictcore HTTP service.
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/petrovick-dev/dictcore/car"
	"github.com/petrovick-dev/dictcore/internal/config"
	"github.com/petrovick-dev/dictcore/internal/httpapi"
	mysqlpersistence "github.com/petrovick-dev/dictcore/internal/persistence/mysql"
)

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
	log.Printf("dictcore listening on %s", address)
	return http.ListenAndServe(address, httpapi.New(service))
}
