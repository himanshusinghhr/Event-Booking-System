package booking

import (
	"sync"

	"github.com/himanshusingh/event-booking/internal/audit"
	"github.com/himanshusingh/event-booking/internal/cache"
	"github.com/himanshusingh/event-booking/internal/repository"
)

// DIContainer provides lazy-loaded booking service following the crm-backend-api DI pattern.
type DIContainer struct {
	service func() (*Service, error)
}

func NewDIContainer(
	eventRepoProvider func() (*repository.EventRepo, error),
	bookingRepoProvider func() (*repository.BookingRepo, error),
	seatRepoProvider func() (*repository.SeatRepo, error),
	seatLockProvider func() (*cache.SeatLock, error),
	eventCacheProvider func() (*cache.EventCache, error),
	auditLoggerProvider func() (*audit.Logger, error),
) *DIContainer {
	dic := &DIContainer{}
	dic.service = newServiceDIProvider(eventRepoProvider, bookingRepoProvider, seatRepoProvider, seatLockProvider, eventCacheProvider, auditLoggerProvider)
	return dic
}

func (d *DIContainer) Service() (*Service, error) { return d.service() }

func newServiceDIProvider(
	eventRepoProvider func() (*repository.EventRepo, error),
	bookingRepoProvider func() (*repository.BookingRepo, error),
	seatRepoProvider func() (*repository.SeatRepo, error),
	seatLockProvider func() (*cache.SeatLock, error),
	eventCacheProvider func() (*cache.EventCache, error),
	auditLoggerProvider func() (*audit.Logger, error),
) func() (*Service, error) {
	var svc *Service
	var mu sync.Mutex
	return func() (*Service, error) {
		mu.Lock()
		defer mu.Unlock()
		if svc == nil {
			eventRepo, err := eventRepoProvider()
			if err != nil {
				return nil, err
			}
			bookingRepo, err := bookingRepoProvider()
			if err != nil {
				return nil, err
			}
			seatRepo, err := seatRepoProvider()
			if err != nil {
				return nil, err
			}
			seatLock, err := seatLockProvider()
			if err != nil {
				return nil, err
			}
			eventCache, err := eventCacheProvider()
			if err != nil {
				return nil, err
			}
			auditLogger, err := auditLoggerProvider()
			if err != nil {
				return nil, err
			}
			svc = newService(eventRepo, bookingRepo, seatRepo, seatLock, eventCache, auditLogger)
		}
		return svc, nil
	}
}
