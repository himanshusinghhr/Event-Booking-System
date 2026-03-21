package main

import (
	"encoding/json"
	"net/http"
	"sync"

	"github.com/himanshusingh/event-booking/internal/booking"
	"github.com/himanshusingh/event-booking/internal/models"
)

type createEventHandler struct {
	bookingService *booking.Service
}

func (h *createEventHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var req models.CreateEventRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		handleHTTPError(w, newHTTPError(http.StatusBadRequest, "invalid request body"))
		return
	}

	if req.Name == "" {
		handleHTTPError(w, newHTTPError(http.StatusBadRequest, "name is required"))
		return
	}
	if req.Rows <= 0 || req.Rows > 26 {
		handleHTTPError(w, newHTTPError(http.StatusBadRequest, "rows must be 1-26 (A through Z)"))
		return
	}
	if req.SeatsPerRow <= 0 {
		handleHTTPError(w, newHTTPError(http.StatusBadRequest, "seats_per_row must be > 0"))
		return
	}
	if req.EventDate.IsZero() {
		handleHTTPError(w, newHTTPError(http.StatusBadRequest, "event_date is required"))
		return
	}

	// CreateEvent inserts the event AND generates all seat rows in one transaction
	event, err := h.bookingService.CreateEvent(r.Context(), &req)
	if err != nil {
		handleHTTPError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, models.NewEventResponse(event))
}

func newCreateEventHandlerDIProvider(dic *diContainer) func() (http.Handler, error) {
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
			h = &createEventHandler{bookingService: svc}
		}
		return h, nil
	}
}
