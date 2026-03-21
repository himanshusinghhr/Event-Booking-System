package main

import (
	"net/http"
	"sync"

	"github.com/google/uuid"
	"github.com/gorilla/mux"

	"github.com/himanshusingh/event-booking/internal/repository"
)

type getBookingHandler struct {
	bookingRepo *repository.BookingRepo
}

func (h *getBookingHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	idStr := mux.Vars(r)["id"]
	id, err := uuid.Parse(idStr)
	if err != nil {
		handleHTTPError(w, newHTTPError(http.StatusBadRequest, "invalid booking id"))
		return
	}

	b, err := h.bookingRepo.GetByID(r.Context(), id)
	if err != nil {
		handleHTTPError(w, newHTTPError(http.StatusNotFound, "booking not found"))
		return
	}

	writeJSON(w, http.StatusOK, b)
}

func newGetBookingHandlerDIProvider(dic *diContainer) func() (http.Handler, error) {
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
			h = &getBookingHandler{bookingRepo: repo}
		}
		return h, nil
	}
}
