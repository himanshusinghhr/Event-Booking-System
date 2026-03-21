package main

import (
	"net/http"
	"sync"

	"github.com/google/uuid"

	"github.com/himanshusingh/event-booking/internal/repository"
)

type listBookingsHandler struct {
	bookingRepo *repository.BookingRepo
}

func (h *listBookingsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	eventIDStr := r.URL.Query().Get("event_id")

	if userID != "" {
		bookings, err := h.bookingRepo.ListByUserID(r.Context(), userID)
		if err != nil {
			handleHTTPError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, bookings)
		return
	}

	if eventIDStr != "" {
		eventID, err := uuid.Parse(eventIDStr)
		if err != nil {
			handleHTTPError(w, newHTTPError(http.StatusBadRequest, "invalid event_id"))
			return
		}
		bookings, err := h.bookingRepo.ListByEventID(r.Context(), eventID)
		if err != nil {
			handleHTTPError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, bookings)
		return
	}

	handleHTTPError(w, newHTTPError(http.StatusBadRequest, "user_id or event_id query param required"))
}

func newListBookingsHandlerDIProvider(dic *diContainer) func() (http.Handler, error) {
	var h http.Handler
	var mu sync.Mutex
	return func() (http.Handler, error) {
		mu.Lock()
		defer mu.Unlock()
		if h == nil {
			repo, err := dic.repository.BookingRepo()
			if err != nil {
				return nil, err
			}
			h = &listBookingsHandler{bookingRepo: repo}
		}
		return h, nil
	}
}
