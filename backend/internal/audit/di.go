package audit

import (
	"sync"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
)

// DIContainer provides lazy-loaded audit singletons following the crm-backend-api DI pattern.
type DIContainer struct {
	conn   func() (driver.Conn, error)
	logger func() (*Logger, error)
}

func NewDIContainer(clickhouseAddr string) (*DIContainer, func()) {
	dic := &DIContainer{}

	var connInstance driver.Conn
	var loggerInstance *Logger

	dic.conn = newConnDIProvider(clickhouseAddr, &connInstance)
	dic.logger = newLoggerDIProvider(dic.conn, &loggerInstance)

	closer := func() {
		if loggerInstance != nil {
			loggerInstance.Close()
		}
		if connInstance != nil {
			connInstance.Close()
		}
	}
	return dic, closer
}

func (d *DIContainer) Logger() (*Logger, error) { return d.logger() }

func newConnDIProvider(addr string, ref *driver.Conn) func() (driver.Conn, error) {
	var mu sync.Mutex
	return func() (driver.Conn, error) {
		mu.Lock()
		defer mu.Unlock()
		if *ref == nil {
			conn, err := newClickHouseConn(addr)
			if err != nil {
				return nil, err
			}
			*ref = conn
		}
		return *ref, nil
	}
}

func newLoggerDIProvider(connProvider func() (driver.Conn, error), ref **Logger) func() (*Logger, error) {
	var mu sync.Mutex
	return func() (*Logger, error) {
		mu.Lock()
		defer mu.Unlock()
		if *ref == nil {
			conn, err := connProvider()
			if err != nil {
				return nil, err
			}
			*ref = newLogger(conn)
		}
		return *ref, nil
	}
}
