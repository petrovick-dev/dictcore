package memory

import (
	"context"
	"errors"
	"testing"

	"github.com/petrovick-dev/dictcore/car"
)

func TestRepositoryCRUD(t *testing.T) {
	repository := NewRepository()
	ctx := context.Background()
	created, err := repository.Create(ctx, car.Car{Brand: "Ford", Model: "Fiesta", Year: 2020, Color: "blue"})
	if err != nil || created.ID == "" {
		t.Fatalf("create = %#v, %v", created, err)
	}
	got, err := repository.Get(ctx, created.ID)
	if err != nil || got != created {
		t.Fatalf("get = %#v, %v", got, err)
	}
	updated, err := repository.Update(ctx, created.ID, car.Car{Brand: "Ford", Model: "Focus", Year: 2021, Color: "red"})
	if err != nil || updated.ID != created.ID || updated.Model != "Focus" {
		t.Fatalf("update = %#v, %v", updated, err)
	}
	values, err := repository.List(ctx)
	if err != nil || len(values) != 1 || values[0] != updated {
		t.Fatalf("list = %#v, %v", values, err)
	}
	if err := repository.Delete(ctx, created.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := repository.Get(ctx, created.ID); !errors.Is(err, car.ErrNotFound) {
		t.Fatalf("get deleted = %v", err)
	}
}

func TestRepositoryRejectsInvalidCar(t *testing.T) {
	if _, err := NewRepository().Create(context.Background(), car.Car{Year: 2020}); !errors.Is(err, car.ErrInvalidCar) {
		t.Fatalf("expected invalid car, got %v", err)
	}
}
