package cubrid

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"sync/atomic"
	"testing"

	"gorm.io/gorm"
)

// pingFailDriver is a database/sql driver whose connections open fine but
// fail every ping, and which counts how many of its connections were closed.
// A pool that was closed closes its idle connections, so the count tells
// whether Initialize released the pool it opened.
type pingFailDriver struct{ closed atomic.Int32 }

func (d *pingFailDriver) Open(string) (driver.Conn, error) { return &pingFailConn{d: d}, nil }

type pingFailConn struct{ d *pingFailDriver }

func (c *pingFailConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("not used") }
func (c *pingFailConn) Begin() (driver.Tx, error)           { return nil, errors.New("not used") }
func (c *pingFailConn) Close() error                        { c.d.closed.Add(1); return nil }
func (c *pingFailConn) Ping(context.Context) error          { return errors.New("server unreachable") }

var pingFailDriverSeq atomic.Int32

func registerPingFailDriver(t *testing.T) (name string, d *pingFailDriver) {
	t.Helper()
	d = &pingFailDriver{}
	name = "cubrid_ping_fail_" + string(rune('a'+pingFailDriverSeq.Add(1)))
	sql.Register(name, d)
	return name, d
}

// When Initialize opens the pool itself and the ping fails, it must close
// that pool: an application that retries gorm.Open while the server is down
// would otherwise keep one unreleased pool per attempt.
func TestInitialize_ClosesOwnPoolWhenPingFails(t *testing.T) {
	name, d := registerPingFailDriver(t)
	_, err := gorm.Open(New(Config{DriverName: name, DSN: "unused"}), &gorm.Config{})
	if err == nil {
		t.Fatal("gorm.Open error = nil, want the ping failure")
	}
	if got := d.closed.Load(); got != 1 {
		t.Fatalf("closed connections = %d, want 1: the pool Initialize opened was not closed", got)
	}
}

// A pool the caller passed in through Config.Conn belongs to the caller;
// Initialize must leave it open when the ping fails.
func TestInitialize_LeavesCallerPoolOpenWhenPingFails(t *testing.T) {
	name, d := registerPingFailDriver(t)
	callerDB, err := sql.Open(name, "unused")
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	defer func() { _ = callerDB.Close() }()
	if _, err := gorm.Open(New(Config{Conn: callerDB}), &gorm.Config{}); err == nil {
		t.Fatal("gorm.Open error = nil, want the ping failure")
	}
	if got := d.closed.Load(); got != 0 {
		t.Fatalf("closed connections = %d, want 0: the caller's pool was closed", got)
	}
	if err := callerDB.Ping(); err == nil || err.Error() != "server unreachable" {
		t.Fatalf("caller's pool Ping = %v, want the driver's ping error (pool still usable)", err)
	}
}
