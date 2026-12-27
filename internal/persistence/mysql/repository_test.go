package mysql

import (
	"context"
	"database/sql"
	"errors"
	"net"
	"slices"
	"testing"

	"github.com/go-sql-driver/mysql"
	"github.com/petrovick-dev/dictcore/car"
)

func TestRepositoryRoutesWithoutFallback(t *testing.T) {
	var attempts []string
	unavailable := errors.New("unavailable")
	pool := func(role string) *sql.DB {
		cfg := mysql.NewConfig()
		cfg.DialFunc = func(context.Context, string, string) (net.Conn, error) {
			attempts = append(attempts, role)
			return nil, unavailable
		}
		connector, err := mysql.NewConnector(cfg)
		if err != nil {
			t.Fatal(err)
		}
		return sql.OpenDB(connector)
	}

	pools := &Pools{master: pool("master"), replica: pool("replica")}
	t.Cleanup(func() { _ = pools.Close() })
	repo := NewRepository(pools)
	ctx := t.Context()
	value := car.Car{Brand: "Example", Model: "Test", Year: 2026, Color: "blue"}
	check := func(operation, role string, err error) {
		t.Helper()
		if !errors.Is(err, unavailable) || !slices.Equal(attempts, []string{role}) {
			t.Errorf("%s: attempted %v, error %v, want only %s", operation, attempts, err, role)
		}
		attempts = nil
	}

	_, err := repo.Get(ctx, "car-test")
	check("get", "replica", err)
	_, err = repo.List(ctx)
	check("list", "replica", err)
	_, err = repo.Create(ctx, value)
	check("create", "master", err)
	_, err = repo.Update(ctx, "car-test", value)
	check("update", "master", err)
	check("delete", "master", repo.Delete(ctx, "car-test"))
	check("migrations", "master", pools.ApplyMigrations(ctx))
}
