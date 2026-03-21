package main

import (
	"net/http"
	"strconv"
	"sync"

	"github.com/himanshusingh/event-booking/internal/models"
	"github.com/himanshusingh/event-booking/internal/repository"
)

type listEventsHandler struct {
	eventRepo *repository.EventRepo
}

func (h *listEventsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))

	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if page <= 0 {
		page = 1
	}
	offset := (page - 1) * limit

	events, err := h.eventRepo.List(r.Context(), limit, offset)
	if err != nil {
		handleHTTPError(w, err)
		return
	}

	resp := make([]*models.EventResponse, len(events))
	for i, e := range events {
		resp[i] = models.NewEventResponse(e)
	}

	writeJSON(w, http.StatusOK, resp)
}

func newListEventsHandlerDIProvider(dic *diContainer) func() (http.Handler, error) {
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
			h = &listEventsHandler{eventRepo: eventRepo}
		}
		return h, nil
	}
}
