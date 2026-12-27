package mysql

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/petrovick-dev/dictcore/car"
	"github.com/petrovick-dev/dictcore/internal/config"
)

func TestRepositoryMySQLIntegration(t *testing.T) {
	cfg, err := config.Load("config.test.json")
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			t.Skip("config.test.json not available; skipping MySQL integration test")
		}
		t.Fatal(err)
	}

	db, err := sql.Open("mysql", cfg.MySQL.DSN())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(2)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		t.Fatal(err)
	}
	if err := ApplyMigrations(ctx, db); err != nil {
		t.Fatal(err)
	}

	repository := NewRepository(db)
	created, err := repository.Create(ctx, car.Car{Brand: "Integration", Model: "Test", Year: 2026, Color: "blue"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = repository.Delete(context.Background(), created.ID) })

	got, err := repository.Get(ctx, created.ID)
	if err != nil || got != created {
		t.Fatalf("get = %#v, %v", got, err)
	}
	updated, err := repository.Update(ctx, created.ID, car.Car{Brand: "Integration", Model: "Updated", Year: 2026, Color: "red"})
	if err != nil || updated.ID != created.ID || updated.Model != "Updated" {
		t.Fatalf("update = %#v, %v", updated, err)
	}
	values, err := repository.List(ctx)
	if err != nil || !containsCar(values, updated.ID) {
		t.Fatalf("list = %#v, %v", values, err)
	}
	if err := repository.Delete(ctx, created.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := repository.Get(ctx, created.ID); !errors.Is(err, car.ErrNotFound) {
		t.Fatalf("get deleted = %v", err)
	}
}

func containsCar(values []car.Car, id string) bool {
	for _, value := range values {
		if value.ID == id {
			return true
		}
	}
	return false
}
