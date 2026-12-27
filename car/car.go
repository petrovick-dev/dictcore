// Package car contains the public domain model and persistence contract for cars.
package car

import (
	"context"
	"errors"
	"strings"
)

const (
	// MinYear is the earliest year accepted for a car.
	MinYear = 1886
	// MaxYear is the latest year accepted for a car.
	MaxYear = 2100
)

var (
	// ErrInvalidCar indicates that a car does not satisfy the domain rules.
	ErrInvalidCar = errors.New("invalid car")
	// ErrInvalidID indicates that a car identifier is empty or invalid.
	ErrInvalidID = errors.New("invalid car id")
	// ErrNotFound indicates that the requested car does not exist.
	ErrNotFound = errors.New("car not found")
)

// Car is the public representation of a car.
type Car struct {
	ID    string `json:"id"`
	Brand string `json:"brand"`
	Model string `json:"model"`
	Year  int    `json:"year"`
	Color string `json:"color"`
}

// Validate checks whether the car satisfies the domain rules.
func (c Car) Validate() error {
	if strings.TrimSpace(c.Brand) == "" || strings.TrimSpace(c.Model) == "" ||
		strings.TrimSpace(c.Color) == "" || c.Year < MinYear || c.Year > MaxYear {
		return ErrInvalidCar
	}
	return nil
}

// Repository is the CRUD contract implemented by persistence adapters.
type Repository interface {
	// Create stores a new car and returns the stored value.
	Create(context.Context, Car) (Car, error)
	// Get retrieves a car by identifier.
	Get(context.Context, string) (Car, error)
	// List retrieves all stored cars.
	List(context.Context) ([]Car, error)
	// Update replaces a car identified by the given identifier.
	Update(context.Context, string, Car) (Car, error)
	// Delete removes a car identified by the given identifier.
	Delete(context.Context, string) error
}
