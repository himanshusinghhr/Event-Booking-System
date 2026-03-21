package main

import (
	"net/http"
	"sync"

	"github.com/google/uuid"
	"github.com/gorilla/mux"

	"github.com/himanshusingh/event-booking/internal/cache"
	"github.com/himanshusingh/event-booking/internal/models"
	"github.com/himanshusingh/event-booking/internal/repository"
)

type getEventHandler struct {
	eventRepo  *repository.EventRepo
	eventCache *cache.EventCache
}

func (h *getEventHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	idStr := mux.Vars(r)["id"]
	id, err := uuid.Parse(idStr)
	if err != nil {
		handleHTTPError(w, newHTTPError(http.StatusBadRequest, "invalid event id"))
		return
	}

	event, err := h.eventRepo.GetByID(r.Context(), id)
	if err != nil {
		handleHTTPError(w, newHTTPError(http.StatusNotFound, "event not found"))
		return
	}

	// Update cache with latest remaining capacity
	h.eventCache.SetRemaining(r.Context(), idStr, event.RemainingCapacity())

	writeJSON(w, http.StatusOK, models.NewEventResponse(event))
}

func newGetEventHandlerDIProvider(dic *diContainer) func() (http.Handler, error) {
	var h http.Handler
	var mu sync.Mutex
	return func() (http.Handler, error) {
		mu.Lock()
		defer mu.Unlock()
		if h == nil {
			eventRepo, err := dic.repository.EventRepo()
			if err != nil {
				return nil, err
			}
			eventCache, err := dic.cache.EventCache()
			if err != nil {
				return nil, err
			}
			h = &getEventHandler{eventRepo: eventRepo, eventCache: eventCache}
		}
		return h, nil
	}
}
