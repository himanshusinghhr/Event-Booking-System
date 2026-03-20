package httpapi

import (
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
)

func newRouter(s *Server) http.Handler {
	r := chi.NewRouter()

	r.Use(requestLogger)
	r.Use(jsonContentType)

	r.Route("/api", func(api chi.Router) {
		api.Get("/health", s.handleHealth)
		api.Get("/events", s.handleListEvents)
		api.Post("/events/{eventID}/book", s.handleBook)
		api.Get("/me/bookings", s.handleMyBookings)
		api.Post("/bookings/{bookingID}/cancel", s.handleCancel)
	})

	// For SPA routing (web UI served by nginx), return 404 for unknown paths.
	r.NotFound(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusNotFound, map[string]any{"message": "not found"})
	})

	return r
}

func requestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Keep it minimal to avoid noisy logs.
		// In a real service we'd log method/path/duration.
		next.ServeHTTP(w, r)
	})
}

func jsonContentType(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.Header.Get("content-type"), "application/json") {
			w.Header().Set("content-type", "application/json")
		}
		next.ServeHTTP(w, r)
	})
}

