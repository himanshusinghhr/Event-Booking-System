package repository

import (
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"
)

// DIContainer provides lazy-loaded repository singletons following the crm-backend-api DI pattern.
type DIContainer struct {
	pool        func() (*pgxpool.Pool, error)
	eventRepo   func() (*EventRepo, error)
	bookingRepo func() (*BookingRepo, error)
	seatRepo    func() (*SeatRepo, error)
}

func NewDIContainer(pgConnStr string) (*DIContainer, func()) {
	dic := &DIContainer{}

	var poolInstance *pgxpool.Pool
	dic.pool = newPoolDIProvider(pgConnStr, &poolInstance)
	dic.eventRepo = newEventRepoDIProvider(dic.pool)
	dic.bookingRepo = newBookingRepoDIProvider(dic.pool)
	dic.seatRepo = newSeatRepoDIProvider(dic.pool)

	closer := func() {
		if poolInstance != nil {
			poolInstance.Close()
		}
	}
	return dic, closer
}

func (d *DIContainer) EventRepo() (*EventRepo, error)     { return d.eventRepo() }
func (d *DIContainer) BookingRepo() (*BookingRepo, error)  { return d.bookingRepo() }
func (d *DIContainer) SeatRepo() (*SeatRepo, error)        { return d.seatRepo() }
func (d *DIContainer) Pool() (*pgxpool.Pool, error)        { return d.pool() }

func newPoolDIProvider(connStr string, ref **pgxpool.Pool) func() (*pgxpool.Pool, error) {
	var mu sync.Mutex
	return func() (*pgxpool.Pool, error) {
		mu.Lock()
		defer mu.Unlock()
		if *ref == nil {
			pool, err := newPostgresPool(connStr)
			if err != nil {
				return nil, err
			}
			*ref = pool
		}
		return *ref, nil
	}
}

func newEventRepoDIProvider(poolProvider func() (*pgxpool.Pool, error)) func() (*EventRepo, error) {
	var repo *EventRepo
	var mu sync.Mutex
	return func() (*EventRepo, error) {
		mu.Lock()
		defer mu.Unlock()
		if repo == nil {
			pool, err := poolProvider()
			if err != nil {
				return nil, err
			}
			repo = newEventRepo(pool)
		}
		return repo, nil
	}
}

func newBookingRepoDIProvider(poolProvider func() (*pgxpool.Pool, error)) func() (*BookingRepo, error) {
	var repo *BookingRepo
	var mu sync.Mutex
	return func() (*BookingRepo, error) {
		mu.Lock()
		defer mu.Unlock()
		if repo == nil {
			pool, err := poolProvider()
			if err != nil {
				return nil, err
			}
			repo = newBookingRepo(pool)
		}
		return repo, nil
	}
}

func newSeatRepoDIProvider(poolProvider func() (*pgxpool.Pool, error)) func() (*SeatRepo, error) {
	var repo *SeatRepo
	var mu sync.Mutex
	return func() (*SeatRepo, error) {
		mu.Lock()
		defer mu.Unlock()
		if repo == nil {
			pool, err := poolProvider()
			if err != nil {
				return nil, err
			}
			repo = newSeatRepo(pool)
		}
		return repo, nil
	}
}
