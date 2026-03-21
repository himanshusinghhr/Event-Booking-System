package main

import (
	"net/http"
	"sync"

	"github.com/google/uuid"
	"github.com/gorilla/mux"

	"github.com/himanshusingh/event-booking/internal/repository"
)

// getEventSeatsHandler returns the seat map for an event — each seat with its status.
// Frontend uses this to render the seat selection grid.
type getEventSeatsHandler struct {
	seatRepo *repository.SeatRepo
}

func (h *getEventSeatsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	idStr := mux.Vars(r)["id"]
	id, err := uuid.Parse(idStr)
	if err != nil {
		handleHTTPError(w, newHTTPError(http.StatusBadRequest, "invalid event id"))
		return
	}

	seats, err := h.seatRepo.GetAvailableSeats(r.Context(), id)
	if err != nil {
		handleHTTPError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, seats)
}

func newGetEventSeatsHandlerDIProvider(dic *diContainer) func() (http.Handler, error) {
	var h http.Handler
	var mu sync.Mutex
	return func() (http.Handler, error) {
		mu.Lock()
		defer mu.Unlock()
		if h == nil {
			repo, err := dic.repository.SeatRepo()
			if err != nil {
				return nil, err
			}
			h = &getEventSeatsHandler{seatRepo: repo}
		}
		return h, nil
	}
}
