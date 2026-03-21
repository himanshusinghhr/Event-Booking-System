package main

import (
	"net/http"
	"sync"

	"github.com/google/uuid"
	"github.com/gorilla/mux"

	"github.com/himanshusingh/event-booking/internal/booking"
)

type deleteEventHandler struct {
	bookingService *booking.Service
}

func (h *deleteEventHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	idStr := mux.Vars(r)["id"]
	eventID, err := uuid.Parse(idStr)
	if err != nil {
		handleHTTPError(w, newHTTPError(http.StatusBadRequest, "invalid event id"))
		return
	}

	if err := h.bookingService.DeleteEvent(r.Context(), eventID); err != nil {
		handleHTTPError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "event deleted"})
}

func newDeleteEventHandlerDIProvider(dic *diContainer) func() (http.Handler, error) {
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
			h = &deleteEventHandler{bookingService: svc}
		}
		return h, nil
	}
}
