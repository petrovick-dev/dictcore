// Package memory provides an in-memory car repository.
package memory

import (
	"context"
	"fmt"
	"sort"
	"sync"

	"github.com/petrovick-dev/dictcore/car"
)

type Repository struct {
	mu     sync.RWMutex
	cars   map[string]car.Car
	nextID uint64
}

// NewRepository returns an in-memory car repository.
func NewRepository() *Repository {
	return &Repository{cars: make(map[string]car.Car)}
}

// Create validates and stores a car in memory.
func (r *Repository) Create(ctx context.Context, value car.Car) (car.Car, error) {
	if err := contextError(ctx); err != nil {
		return car.Car{}, err
	}
	if err := value.Validate(); err != nil {
		return car.Car{}, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.nextID++
	value.ID = fmt.Sprintf("car-%d", r.nextID)
	r.cars[value.ID] = value
	return value, nil
}

// Get retrieves a car from memory by identifier.
func (r *Repository) Get(ctx context.Context, id string) (car.Car, error) {
	if err := contextError(ctx); err != nil {
		return car.Car{}, err
	}
	if id == "" {
		return car.Car{}, car.ErrInvalidID
	}
	r.mu.RLock()
	value, ok := r.cars[id]
	r.mu.RUnlock()
	if !ok {
		return car.Car{}, car.ErrNotFound
	}
	return value, nil
}

// List retrieves all cars from memory in identifier order.
func (r *Repository) List(ctx context.Context) ([]car.Car, error) {
	if err := contextError(ctx); err != nil {
		return nil, err
	}
	r.mu.RLock()
	values := make([]car.Car, 0, len(r.cars))
	for _, value := range r.cars {
		values = append(values, value)
	}
	r.mu.RUnlock()
	sort.Slice(values, func(i, j int) bool { return values[i].ID < values[j].ID })
	return values, nil
}

// Update validates and stores changes to a car in memory.
func (r *Repository) Update(ctx context.Context, id string, value car.Car) (car.Car, error) {
	if err := contextError(ctx); err != nil {
		return car.Car{}, err
	}
	if id == "" {
		return car.Car{}, car.ErrInvalidID
	}
	if err := value.Validate(); err != nil {
		return car.Car{}, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.cars[id]; !ok {
		return car.Car{}, car.ErrNotFound
	}
	value.ID = id
	r.cars[id] = value
	return value, nil
}

// Delete removes a car from memory by identifier.
func (r *Repository) Delete(ctx context.Context, id string) error {
	if err := contextError(ctx); err != nil {
		return err
	}
	if id == "" {
		return car.ErrInvalidID
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.cars[id]; !ok {
		return car.ErrNotFound
	}
	delete(r.cars, id)
	return nil
}

func contextError(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		return nil
	}
}
