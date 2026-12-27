// Package mysql provides a MySQL-backed car repository.
package mysql

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"

	"github.com/petrovick-dev/dictcore/car"
)

const (
	createQuery = `INSERT INTO cars (id, brand, model, year, color) VALUES (?, ?, ?, ?, ?)`
	getQuery    = `SELECT id, brand, model, year, color FROM cars WHERE id = ?`
	listQuery   = `SELECT id, brand, model, year, color FROM cars ORDER BY id`
	updateQuery = `UPDATE cars SET brand = ?, model = ?, year = ?, color = ? WHERE id = ?`
	deleteQuery = `DELETE FROM cars WHERE id = ?`
)

type reader interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

type writer interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

// Repository reads cars from the replica and writes them to the master.
type Repository struct {
	replica reader
	master  writer
}

// NewRepository limits each pool to the operations allowed for its role.
func NewRepository(pools *Pools) *Repository {
	return &Repository{replica: pools.replica, master: pools.master}
}

// Create validates and persists a car in MySQL.
func (r *Repository) Create(ctx context.Context, value car.Car) (car.Car, error) {
	if err := value.Validate(); err != nil {
		return car.Car{}, err
	}
	id, err := newID()
	if err != nil {
		return car.Car{}, err
	}
	value.ID = id
	if _, err := r.master.ExecContext(ctx, createQuery, value.ID, value.Brand, value.Model, value.Year, value.Color); err != nil {
		return car.Car{}, err
	}
	return value, nil
}

// Get retrieves a car from MySQL by identifier.
func (r *Repository) Get(ctx context.Context, id string) (car.Car, error) {
	if id == "" {
		return car.Car{}, car.ErrInvalidID
	}
	var value car.Car
	err := r.replica.QueryRowContext(ctx, getQuery, id).Scan(&value.ID, &value.Brand, &value.Model, &value.Year, &value.Color)
	if errors.Is(err, sql.ErrNoRows) {
		return car.Car{}, car.ErrNotFound
	}
	if err != nil {
		return car.Car{}, err
	}
	return value, nil
}

// List retrieves all cars from MySQL in identifier order.
func (r *Repository) List(ctx context.Context) ([]car.Car, error) {
	rows, err := r.replica.QueryContext(ctx, listQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	values := make([]car.Car, 0)
	for rows.Next() {
		var value car.Car
		if err := rows.Scan(&value.ID, &value.Brand, &value.Model, &value.Year, &value.Color); err != nil {
			return nil, err
		}
		values = append(values, value)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return values, nil
}

// Update validates and persists changes to a car in MySQL.
func (r *Repository) Update(ctx context.Context, id string, value car.Car) (car.Car, error) {
	if id == "" {
		return car.Car{}, car.ErrInvalidID
	}
	if err := value.Validate(); err != nil {
		return car.Car{}, err
	}
	result, err := r.master.ExecContext(ctx, updateQuery, value.Brand, value.Model, value.Year, value.Color, id)
	if err != nil {
		return car.Car{}, err
	}
	matched, err := result.RowsAffected()
	if err != nil {
		return car.Car{}, err
	}
	if matched == 0 {
		return car.Car{}, car.ErrNotFound
	}
	value.ID = id
	return value, nil
}

// Delete removes a car from MySQL by identifier.
func (r *Repository) Delete(ctx context.Context, id string) error {
	if id == "" {
		return car.ErrInvalidID
	}
	result, err := r.master.ExecContext(ctx, deleteQuery, id)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return car.ErrNotFound
	}
	return nil
}

func newID() (string, error) {
	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		return "", err
	}
	return "car-" + hex.EncodeToString(random[:]), nil
}
