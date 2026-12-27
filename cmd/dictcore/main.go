// Package main runs the dictcore HTTP service.
package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	_ "github.com/go-sql-driver/mysql"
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
	db, err := sql.Open("mysql", cfg.MySQL.DSN())
	if err != nil {
		log.Fatalf("cannot open MySQL pool: %v", err)
	}
	defer db.Close()
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)
	db.SetConnMaxIdleTime(5 * time.Minute)

	pingContext, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(pingContext); err != nil {
		log.Fatalf("cannot connect to MySQL: %v", err)
	}
	if err := mysqlpersistence.ApplyMigrations(pingContext, db); err != nil {
		log.Fatalf("cannot apply MySQL migrations: %v", err)
	}

	repository := mysqlpersistence.NewRepository(db)
	service := car.NewService(repository)
	address := ":" + strconv.Itoa(cfg.HTTP.Port)
	log.Printf("dictcore listening on %s", address)
	log.Fatal(http.ListenAndServe(address, httpapi.New(service)))
}
