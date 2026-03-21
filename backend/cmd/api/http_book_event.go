package main

import (
	"encoding/json"
	"net/http"
	"sync"

	"github.com/google/uuid"
	"github.com/gorilla/mux"

	"github.com/himanshusingh/event-booking/internal/booking"
	"github.com/himanshusingh/event-booking/internal/models"
)

type bookEventHandler struct {
	bookingService *booking.Service
}

func (h *bookEventHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	idStr := mux.Vars(r)["id"]
	eventID, err := uuid.Parse(idStr)
	if err != nil {
		handleHTTPError(w, newHTTPError(http.StatusBadRequest, "invalid event id"))
		return
	}

	var req models.BookRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		handleHTTPError(w, newHTTPError(http.StatusBadRequest, "invalid request body"))
		return
	}
	if req.UserID == "" {
		handleHTTPError(w, newHTTPError(http.StatusBadRequest, "user_id is required"))
		return
	}
	if len(req.Seats) == 0 {
		handleHTTPError(w, newHTTPError(http.StatusBadRequest, "seats is required (e.g. [\"A1\",\"A2\"])"))
		return
	}

	b, err := h.bookingService.Book(r.Context(), eventID, req.UserID, req.Seats)
	if err != nil {
		handleHTTPError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, b)
}

func newBookEventHandlerDIProvider(dic *diContainer) func() (http.Handler, error) {
	var h http.Handler
	var mu sync.Mutex
	return func() (http.Handler, error) {
		mu.Lock()
		defer mu.Unlock()
		if h == nil {
			svc, err := dic.booking.Service()
			if err != nil {
				return nil, err
			}
			h = &bookEventHandler{bookingService: svc}
		}
		return h, nil
	}
}
