// Package httpapi provides the HTTP API for car operations.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/petrovick-dev/dictcore/car"
)

// Service provides the car operations used by the HTTP handler.
type Service interface {
	// Create creates a car.
	Create(context.Context, car.Car) (car.Car, error)
	// Get retrieves a car by identifier.
	Get(context.Context, string) (car.Car, error)
	// List retrieves all cars.
	List(context.Context) ([]car.Car, error)
	// Update updates a car by identifier.
	Update(context.Context, string, car.Car) (car.Car, error)
	// Delete deletes a car by identifier.
	Delete(context.Context, string) error
}

// Handler serves the car HTTP API.
type Handler struct{ service Service }

// New returns an HTTP handler backed by the given service.
func New(service Service) http.Handler {
	return &Handler{service: service}
}

// ServeHTTP handles HTTP requests for the car API.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.Trim(r.URL.Path, "/")
	parts := strings.Split(path, "/")
	if path == "cars" {
		if r.Method == http.MethodPost {
			h.create(w, r)
			return
		}
		if r.Method == http.MethodGet {
			h.list(w, r)
			return
		}
		methodNotAllowed(w)
		return
	}
	if len(parts) == 2 && parts[0] == "cars" && parts[1] != "" {
		switch r.Method {
		case http.MethodGet:
			h.get(w, r, parts[1])
		case http.MethodPut:
			h.update(w, r, parts[1])
		case http.MethodDelete:
			h.delete(w, r, parts[1])
		default:
			methodNotAllowed(w)
		}
		return
	}
	writeError(w, http.StatusNotFound, "resource not found")
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var value car.Car
	if err := decodeJSON(r, &value); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request")
		return
	}
	if value.ID != "" {
		writeError(w, http.StatusBadRequest, car.ErrInvalidCar.Error())
		return
	}
	created, err := h.service.Create(r.Context(), value)
	if err != nil {
		handleError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	values, err := h.service.List(r.Context())
	if err != nil {
		handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, values)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request, id string) {
	value, err := h.service.Get(r.Context(), id)
	if err != nil {
		handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, value)
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request, id string) {
	var value car.Car
	if err := decodeJSON(r, &value); err != nil || value.ID != "" {
		writeError(w, http.StatusBadRequest, "invalid request")
		return
	}
	updated, err := h.service.Update(r.Context(), id, value)
	if err != nil {
		handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.service.Delete(r.Context(), id); err != nil {
		handleError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func decodeJSON(r *http.Request, destination any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
		return err
	}
	var extra any
	if err := decoder.Decode(&extra); err == nil {
		return errors.New("multiple JSON values")
	} else if !errors.Is(err, io.EOF) {
		return err
	}
	return nil
}

func handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, car.ErrInvalidCar), errors.Is(err, car.ErrInvalidID):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, car.ErrNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}

func methodNotAllowed(w http.ResponseWriter) {
	writeError(w, http.StatusBadRequest, "method not allowed")
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
