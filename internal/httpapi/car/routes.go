package carapi

import (
	"net/http"
	"strings"
)

// Routes returns the routes owned by the Car resource.
func (h *Handler) Routes() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := strings.Trim(r.URL.Path, "/")
		parts := strings.Split(path, "/")
		if path == "cars" {
			switch r.Method {
			case http.MethodPost:
				h.create(w, r)
			case http.MethodGet:
				h.list(w, r)
			default:
				writeError(w, http.StatusBadRequest, "method not allowed")
			}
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
				writeError(w, http.StatusBadRequest, "method not allowed")
			}
			return
		}
		writeError(w, http.StatusNotFound, "resource not found")
	})
}
