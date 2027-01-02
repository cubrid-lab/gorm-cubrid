package cubrid

import (
	"database/sql"
	"database/sql/driver"
	"errors"
	"testing"

	"gorm.io/gorm"
)

// noConnDriver satisfies database/sql registration so gorm can be opened with
// SkipPing and no server; the migrator path under test never queries the DB.
type noConnDriver struct{}

func (noConnDriver) Open(string) (driver.Conn, error) {
	return nil, errors.New("no connection in unit test")
}

func init() { sql.Register("cubrid-unit-noconn", noConnDriver{}) }

// AlterColumn must return an error, not panic, when the value cannot be parsed
// into a schema (stmt.Schema is nil), matching HasColumn/HasIndex/DropIndex.
func TestAlterColumn_NilSchemaReturnsError(t *testing.T) {
	db, err := gorm.Open(New(Config{DriverName: "cubrid-unit-noconn", DSN: "cubrid://public:@localhost:33000/demodb", SkipPing: true}), &gorm.Config{DisableAutomaticPing: true})
	if err != nil {
		t.Fatalf("gorm.Open() error = %v", err)
	}
	m := db.Migrator().(Migrator)
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("AlterColumn panicked with nil schema: %v", r)
		}
	}()
	if err := m.AlterColumn("table_name", "column"); err == nil {
		t.Fatal("AlterColumn() error = nil, want error for nil schema")
	}
}
