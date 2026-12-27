package mysql

import (
	"context"
	"errors"
	"os"
	"slices"
	"testing"
	"time"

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

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	pools, err := Open(ctx, cfg.MySQL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = pools.Close() })
	if err := pools.ApplyMigrations(ctx); err != nil {
		t.Fatal(err)
	}

	repository := NewRepository(pools)
	created, err := repository.Create(ctx, car.Car{Brand: "Integration", Model: "Test", Year: 2026, Color: "blue"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := repository.Delete(cleanupCtx, created.ID); err != nil && !errors.Is(err, car.ErrNotFound) {
			t.Error(err)
		}
	})

	awaitReplica(t, ctx, func() (bool, error) {
		got, err := repository.Get(ctx, created.ID)
		if errors.Is(err, car.ErrNotFound) {
			return false, nil
		}
		return got == created, err
	})
	updated, err := repository.Update(ctx, created.ID, car.Car{Brand: "Integration", Model: "Updated", Year: 2026, Color: "red"})
	if err != nil || updated.ID != created.ID || updated.Model != "Updated" {
		t.Fatalf("update = %#v, %v", updated, err)
	}
	if got, err := repository.Update(ctx, updated.ID, updated); err != nil || got != updated {
		t.Fatalf("unchanged update = %#v, %v", got, err)
	}
	awaitReplica(t, ctx, func() (bool, error) {
		values, err := repository.List(ctx)
		return slices.Contains(values, updated), err
	})
	if err := repository.Delete(ctx, created.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := repository.Update(ctx, created.ID, updated); !errors.Is(err, car.ErrNotFound) {
		t.Fatalf("update deleted = %v", err)
	}
	awaitReplica(t, ctx, func() (bool, error) {
		_, err := repository.Get(ctx, created.ID)
		if errors.Is(err, car.ErrNotFound) {
			return true, nil
		}
		return false, err
	})
}

// Only the integration test waits for replication. The API returns each read as-is.
func awaitReplica(t *testing.T, ctx context.Context, ready func() (bool, error)) {
	t.Helper()
	for {
		ok, err := ready()
		if err != nil {
			t.Fatal(err)
		}
		if ok {
			return
		}
		select {
		case <-ctx.Done():
			t.Fatalf("waiting for replica: %v", ctx.Err())
		case <-time.After(50 * time.Millisecond):
		}
	}
}
