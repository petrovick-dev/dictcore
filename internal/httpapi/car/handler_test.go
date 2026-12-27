package carapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	domaincar "github.com/petrovick-dev/dictcore/car"
	"github.com/petrovick-dev/dictcore/internal/httpapi/middleware"
	"github.com/petrovick-dev/dictcore/internal/persistence/memory"
	pixlogger "github.com/petrovick-dev/pix-logger"
)

func TestHandlerCRUD(t *testing.T) {
	handler := New(domaincar.NewService(memory.NewRepository())).Routes()
	created := request(t, handler, http.MethodPost, "/cars", `{"brand":"Ford","model":"Fiesta","year":2020,"color":"blue"}`)
	if created.Code != http.StatusCreated {
		t.Fatalf("create status = %d", created.Code)
	}
	var value domaincar.Car
	decodeResponse(t, created, &value)
	if value.ID == "" {
		t.Fatal("create did not return an id")
	}

	got := request(t, handler, http.MethodGet, "/cars/"+value.ID, "")
	if got.Code != http.StatusOK {
		t.Fatalf("get status = %d", got.Code)
	}
	updated := request(t, handler, http.MethodPut, "/cars/"+value.ID, `{"brand":"Ford","model":"Focus","year":2021,"color":"red"}`)
	if updated.Code != http.StatusOK {
		t.Fatalf("update status = %d", updated.Code)
	}
	list := request(t, handler, http.MethodGet, "/cars", "")
	if list.Code != http.StatusOK {
		t.Fatalf("list status = %d", list.Code)
	}
	deleted := request(t, handler, http.MethodDelete, "/cars/"+value.ID, "")
	if deleted.Code != http.StatusNoContent || deleted.Body.Len() != 0 {
		t.Fatalf("delete response = %d, body %q", deleted.Code, deleted.Body.String())
	}
	notFound := request(t, handler, http.MethodGet, "/cars/"+value.ID, "")
	if notFound.Code != http.StatusNotFound {
		t.Fatalf("missing status = %d", notFound.Code)
	}
}

func TestHandlerEmitsRequestLog(t *testing.T) {
	logger := &recordingLogger{}
	resource := New(domaincar.NewService(memory.NewRepository())).Routes()
	handler := middleware.RequestLogger(resource, logger)
	request(t, handler, http.MethodGet, "/cars", "")
	if logger.messages != 3 || logger.last != "HTTP request finished" {
		t.Fatalf("logger messages=%d last=%q", logger.messages, logger.last)
	}
	if len(logger.records) != 3 {
		t.Fatalf("logger records=%d", len(logger.records))
	}
	firstID, ok := logger.records[0]["requestId"].(string)
	if !ok || firstID == "" {
		t.Fatalf("missing request id: %#v", logger.records[0])
	}
	for index, record := range logger.records[1:] {
		if record["requestId"] != firstID {
			t.Fatalf("record %d request id = %#v, want %q", index+1, record["requestId"], firstID)
		}
	}
}

func TestHandlerValidationAndMalformedJSON(t *testing.T) {
	handler := New(domaincar.NewService(memory.NewRepository())).Routes()
	for _, body := range []string{`{"brand":"Ford","model":"Fiesta","year":1885,"color":"blue"}`, `{`, `{"brand":"Ford","model":"Fiesta","year":2020,"color":"blue"} {}`} {
		response := request(t, handler, http.MethodPost, "/cars", body)
		if response.Code != http.StatusBadRequest {
			t.Errorf("body %q status = %d", body, response.Code)
		}
	}
}

func TestHandlerMapsRepositoryFailureToInternalServerError(t *testing.T) {
	response := httptest.NewRecorder()
	handler := New(failingRepository{}).Routes()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/cars", nil))
	if response.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", response.Code)
	}
}

func request(t *testing.T, handler http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

func decodeResponse(t *testing.T, response *httptest.ResponseRecorder, destination any) {
	t.Helper()
	if err := json.NewDecoder(response.Body).Decode(destination); err != nil {
		t.Fatal(err)
	}
}

type failingRepository struct{}

type recordingLogger struct {
	messages int
	last     string
	records  []pixlogger.Fields
}

func (l *recordingLogger) Info(message string, fields ...pixlogger.Fields) error {
	l.messages++
	l.last = message
	if len(fields) > 0 {
		l.records = append(l.records, fields[0])
	}
	return nil
}

func (l *recordingLogger) Error(message string, fields ...pixlogger.Fields) error {
	l.messages++
	l.last = message
	if len(fields) > 0 {
		l.records = append(l.records, fields[0])
	}
	return nil
}

func (failingRepository) Create(context.Context, domaincar.Car) (domaincar.Car, error) {
	return domaincar.Car{}, errors.New("database down")
}
func (failingRepository) Get(context.Context, string) (domaincar.Car, error) {
	return domaincar.Car{}, errors.New("database down")
}
func (failingRepository) List(context.Context) ([]domaincar.Car, error) {
	return nil, errors.New("database down")
}
func (failingRepository) Update(context.Context, string, domaincar.Car) (domaincar.Car, error) {
	return domaincar.Car{}, errors.New("database down")
}
func (failingRepository) Delete(context.Context, string) error { return errors.New("database down") }
