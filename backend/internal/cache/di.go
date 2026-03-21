package cache

import (
	"sync"

	"github.com/redis/go-redis/v9"
)

// DIContainer provides lazy-loaded cache singletons following the crm-backend-api DI pattern.
type DIContainer struct {
	redisClient func() (*redis.Client, error)
	seatLock    func() (*SeatLock, error)
	eventCache  func() (*EventCache, error)
}

func NewDIContainer(redisAddr string) (*DIContainer, func()) {
	dic := &DIContainer{}

	var clientInstance *redis.Client
	dic.redisClient = newRedisClientDIProvider(redisAddr, &clientInstance)
	dic.seatLock = newSeatLockDIProvider(dic.redisClient)
	dic.eventCache = newEventCacheDIProvider(dic.redisClient)

	closer := func() {
		if clientInstance != nil {
			clientInstance.Close()
		}
	}
	return dic, closer
}

func (d *DIContainer) RedisClient() (*redis.Client, error) { return d.redisClient() }
func (d *DIContainer) SeatLock() (*SeatLock, error)         { return d.seatLock() }
func (d *DIContainer) EventCache() (*EventCache, error)     { return d.eventCache() }

func newRedisClientDIProvider(addr string, ref **redis.Client) func() (*redis.Client, error) {
	var mu sync.Mutex
	return func() (*redis.Client, error) {
		mu.Lock()
		defer mu.Unlock()
		if *ref == nil {
			client, err := newRedisClient(addr)
			if err != nil {
				return nil, err
			}
			*ref = client
		}
		return *ref, nil
	}
}

func newSeatLockDIProvider(clientProvider func() (*redis.Client, error)) func() (*SeatLock, error) {
	var lock *SeatLock
	var mu sync.Mutex
	return func() (*SeatLock, error) {
		mu.Lock()
		defer mu.Unlock()
		if lock == nil {
			client, err := clientProvider()
			if err != nil {
				return nil, err
			}
			lock = newSeatLock(client)
		}
		return lock, nil
	}
}

func newEventCacheDIProvider(clientProvider func() (*redis.Client, error)) func() (*EventCache, error) {
	var ec *EventCache
	var mu sync.Mutex
	return func() (*EventCache, error) {
		mu.Lock()
		defer mu.Unlock()
		if ec == nil {
			client, err := clientProvider()
			if err != nil {
				return nil, err
			}
			ec = newEventCache(client)
		}
		return ec, nil
	}
}
