package carapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	domaincar "github.com/petrovick-dev/dictcore/car"
	"github.com/petrovick-dev/dictcore/internal/httpapi/middleware"
	pixlogger "github.com/petrovick-dev/pix-logger"
)

// Service is the application service required by the Car HTTP adapter.
type Service interface {
	Create(context.Context, domaincar.Car) (domaincar.Car, error)
	Get(context.Context, string) (domaincar.Car, error)
	List(context.Context) ([]domaincar.Car, error)
	Update(context.Context, string, domaincar.Car) (domaincar.Car, error)
	Delete(context.Context, string) error
}

// Handler contains only the Car resource adapter.
type Handler struct{ service Service }

func New(service Service) *Handler { return &Handler{service: service} }

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	logger := middleware.LoggerFromContext(r.Context())
	var value domaincar.Car
	if err := decodeJSON(r, &value); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request")
		return
	}
	if value.ID != "" {
		writeError(w, http.StatusBadRequest, domaincar.ErrInvalidCar.Error())
		return
	}
	created, err := h.service.Create(r.Context(), value)
	if err != nil {
		_ = logger.Error("HTTP request error", pixlogger.Fields{"err": err})
		handleError(w, err)
		return
	}
	_ = logger.Info("Car created", pixlogger.Fields{"carId": created.ID})
	writeJSON(w, http.StatusCreated, created)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	logger := middleware.LoggerFromContext(r.Context())
	values, err := h.service.List(r.Context())
	if err != nil {
		_ = logger.Error("HTTP request error", pixlogger.Fields{"err": err})
		handleError(w, err)
		return
	}
	_ = logger.Info("Cars listed", pixlogger.Fields{"count": len(values)})
	writeJSON(w, http.StatusOK, values)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request, id string) {
	logger := middleware.LoggerFromContext(r.Context())
	value, err := h.service.Get(r.Context(), id)
	if err != nil {
		_ = logger.Error("HTTP request error", pixlogger.Fields{"err": err})
		handleError(w, err)
		return
	}
	_ = logger.Info("Car retrieved", pixlogger.Fields{"carId": id})
	writeJSON(w, http.StatusOK, value)
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request, id string) {
	logger := middleware.LoggerFromContext(r.Context())
	var value domaincar.Car
	if err := decodeJSON(r, &value); err != nil || value.ID != "" {
		writeError(w, http.StatusBadRequest, "invalid request")
		return
	}
	updated, err := h.service.Update(r.Context(), id, value)
	if err != nil {
		_ = logger.Error("HTTP request error", pixlogger.Fields{"err": err})
		handleError(w, err)
		return
	}
	_ = logger.Info("Car updated", pixlogger.Fields{"carId": id})
	writeJSON(w, http.StatusOK, updated)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request, id string) {
	logger := middleware.LoggerFromContext(r.Context())
	if err := h.service.Delete(r.Context(), id); err != nil {
		_ = logger.Error("HTTP request error", pixlogger.Fields{"err": err})
		handleError(w, err)
		return
	}
	_ = logger.Info("Car deleted", pixlogger.Fields{"carId": id})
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
	case errors.Is(err, domaincar.ErrInvalidCar), errors.Is(err, domaincar.ErrInvalidID):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, domaincar.ErrNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
