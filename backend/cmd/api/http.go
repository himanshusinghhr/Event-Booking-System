package main

import (
	"encoding/json"
	"errors"
	"io/ioutil"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/mux"

	"github.com/himanshusingh/event-booking/internal/booking"
)

const applicationJSON = "application/json"

// HTTPError is a structured error that maps to an HTTP status code.
type HTTPError struct {
	Code    int    `json:"-"`
	Message string `json:"message"`
}

func (e *HTTPError) Error() string { return e.Message }

func newHTTPError(code int, msg string) *HTTPError {
	return &HTTPError{Code: code, Message: msg}
}

// httpHandlers holds lazy-loaded handler providers (same pattern as crm-backend-api).
type httpHandlers struct {
	health        func() (http.Handler, error)
	createEvent   func() (http.Handler, error)
	getSwagger    func() (http.Handler, error) // New handler for Swagger
	listEvents    func() (http.Handler, error)
	getEvent      func() (http.Handler, error)
	getEventSeats func() (http.Handler, error)
	deleteEvent   func() (http.Handler, error)
	bookEvent     func() (http.Handler, error)
	cancelBooking func() (http.Handler, error)
	getBooking    func() (http.Handler, error)
	listBookings  func() (http.Handler, error)
}

func newHTTPHandlers(dic *diContainer) *httpHandlers {
	return &httpHandlers{
		health:        newHealthHandlerDIProvider(),
		createEvent:   newCreateEventHandlerDIProvider(dic),
		listEvents:    newListEventsHandlerDIProvider(dic),
		getSwagger:    newSwaggerHandlerDIProvider(), // Initialize Swagger handler
		getEvent:      newGetEventHandlerDIProvider(dic),
		getEventSeats: newGetEventSeatsHandlerDIProvider(dic),
		deleteEvent:   newDeleteEventHandlerDIProvider(dic),
		bookEvent:     newBookEventHandlerDIProvider(dic),
		cancelBooking: newCancelBookingHandlerDIProvider(dic),
		getBooking:    newGetBookingHandlerDIProvider(dic),
		listBookings:  newListBookingsHandlerDIProvider(dic),
	}
}

// route defines a route entry for table-driven registration.
type route struct {
	method   string
	path     string
	provider func() (http.Handler, error)
}

func newHTTPRouterDIProvider(dic *diContainer) func() (http.Handler, error) {
	var router http.Handler
	var mu sync.Mutex
	return func() (http.Handler, error) {
		mu.Lock()
		defer mu.Unlock()
		if router == nil {
			r, err := newHTTPRouter(dic)
			if err != nil {
				return nil, err
			}
			router = r
		}
		return router, nil
	}
}

func newHTTPRouter(dic *diContainer) (http.Handler, error) {
	r := mux.NewRouter()

	routes := []route{
		{"GET", "/swagger.yaml", dic.httpHandlers.getSwagger}, // New Swagger route
		{"GET", "/healthz", dic.httpHandlers.health},
		{"POST", "/api/v1/events", dic.httpHandlers.createEvent},
		{"GET", "/api/v1/events", dic.httpHandlers.listEvents},
		{"GET", "/api/v1/events/{id}", dic.httpHandlers.getEvent},
		{"GET", "/api/v1/events/{id}/seats", dic.httpHandlers.getEventSeats},
		{"DELETE", "/api/v1/events/{id}", dic.httpHandlers.deleteEvent},
		{"POST", "/api/v1/events/{id}/book", dic.httpHandlers.bookEvent},
		{"POST", "/api/v1/bookings/{id}/cancel", dic.httpHandlers.cancelBooking},
		{"GET", "/api/v1/bookings/{id}", dic.httpHandlers.getBooking},
		{"GET", "/api/v1/bookings", dic.httpHandlers.listBookings},
	}

	for _, rt := range routes {
		handler, err := rt.provider()
		if err != nil {
			return nil, err
		}
		r.Handle(rt.path, handler).Methods(rt.method)
	}

	return withMiddleware(r), nil
}

// newSwaggerHandlerDIProvider creates a handler to serve the swagger.yaml file.
func newSwaggerHandlerDIProvider() func() (http.Handler, error) {
	return func() (http.Handler, error) {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			swaggerContent, err := ioutil.ReadFile("./swagger.yaml") // Path changed
			if err != nil {
				http.Error(w, "Swagger file not found", http.StatusNotFound)
				return
			}
			w.Header().Set("Content-Type", "text/yaml")
			w.Write(swaggerContent)
		}), nil
	}
}


func withMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", applicationJSON)
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		log.Printf("%s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, code int, data interface{}) {
	w.WriteHeader(code)
	if data != nil {
		json.NewEncoder(w).Encode(data)
	}
}

func handleHTTPError(w http.ResponseWriter, err error) {
	var httpErr *HTTPError
	if errors.As(err, &httpErr) {
		writeJSON(w, httpErr.Code, httpErr)
		return
	}

	switch {
	case errors.Is(err, booking.ErrSeatsTaken):
		writeJSON(w, http.StatusConflict, map[string]string{"message": err.Error()})
	case errors.Is(err, booking.ErrAlreadyCancelled):
		writeJSON(w, http.StatusConflict, map[string]string{"message": "booking already cancelled or not found"})
	case errors.Is(err, booking.ErrEventHasActiveBookings):
		writeJSON(w, http.StatusConflict, map[string]string{"message": "event has active bookings, cancel them first"}) // This error is no longer returned by service, but kept for compatibility
	default:
		log.Printf("ERROR: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "internal server error"})
	}
}
