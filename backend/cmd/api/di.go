package main

import (
	"net/http"

	"github.com/himanshusingh/event-booking/internal/audit"
	"github.com/himanshusingh/event-booking/internal/booking"
	"github.com/himanshusingh/event-booking/internal/cache"
	"github.com/himanshusingh/event-booking/internal/repository"
)

// diContainer is the root dependency injection container, following the crm-backend-api pattern.
// Sub-systems are exposed as interfaces so the root container doesn't depend on concrete types.
type diContainer struct {
	httpRouter   func() (http.Handler, error)
	httpHandlers *httpHandlers

	repository interface {
		EventRepo() (*repository.EventRepo, error)
		BookingRepo() (*repository.BookingRepo, error)
		SeatRepo() (*repository.SeatRepo, error)
	}
	cache interface {
		SeatLock() (*cache.SeatLock, error)
		EventCache() (*cache.EventCache, error)
	}
	audit interface {
		Logger() (*audit.Logger, error)
	}
	booking interface {
		Service() (*booking.Service, error)
	}
}

func newDIContainer(flg *flags) (*diContainer, func()) {
	dic := &diContainer{}

	// Wire sub-containers (each creates lazy singletons internally)
	repoDIC, closeRepo := repository.NewDIContainer(flg.pgConnStr)
	dic.repository = repoDIC

	cacheDIC, closeCache := cache.NewDIContainer(flg.redisAddr)
	dic.cache = cacheDIC

	auditDIC, closeAudit := audit.NewDIContainer(flg.clickhouseAddr)
	dic.audit = auditDIC

	dic.booking = booking.NewDIContainer(
		repoDIC.EventRepo,
		repoDIC.BookingRepo,
		repoDIC.SeatRepo,
		cacheDIC.SeatLock,
		cacheDIC.EventCache,
		auditDIC.Logger,
	)

	// Wire HTTP handlers and router
	dic.httpHandlers = newHTTPHandlers(dic)
	dic.httpRouter = newHTTPRouterDIProvider(dic)

	// Close in reverse order
	closer := func() {
		closeAudit()
		closeCache()
		closeRepo()
	}
	return dic, closer
}
