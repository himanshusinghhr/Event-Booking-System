package main

import (
	"net/http"
	"sync"

	"github.com/google/uuid"
	"github.com/gorilla/mux"

	"github.com/himanshusingh/event-booking/internal/booking"
	"github.com/himanshusingh/event-booking/internal/models"
)

type cancelBookingHandler struct {
	bookingService *booking.Service
}

func (h *cancelBookingHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	idStr := mux.Vars(r)["id"]
	bookingID, err := uuid.Parse(idStr)
	if err != nil {
		handleHTTPError(w, newHTTPError(http.StatusBadRequest, "invalid booking id"))
		return
	}

	b, err := h.bookingService.Cancel(r.Context(), bookingID)
	if err != nil {
		handleHTTPError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, &models.CancelResponse{
		BookingID:     b.ID,
		Status:        b.Status,
		SeatsReleased: b.Seats,
	})
}

func newCancelBookingHandlerDIProvider(dic *diContainer) func() (http.Handler, error) {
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
			h = &cancelBookingHandler{bookingService: svc}
		}
		return h, nil
	}
}
