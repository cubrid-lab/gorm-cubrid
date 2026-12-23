package cubrid

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
)

type lockPool struct{}

func (lockPool) PrepareContext(context.Context, string) (*sql.Stmt, error) { return nil, nil }
func (lockPool) ExecContext(context.Context, string, ...interface{}) (sql.Result, error) {
	return nil, nil
}
func (lockPool) QueryContext(context.Context, string, ...interface{}) (*sql.Rows, error) {
	return nil, nil
}
func (lockPool) QueryRowContext(context.Context, string, ...interface{}) *sql.Row { return nil }

type lockRow struct{ ID int }

// CUBRID accepts only FOR UPDATE [OF table]. Other locks must fail loudly;
// dropping them would silently change what the query protects.
func TestLockingClause(t *testing.T) {
	db, err := gorm.Open(New(Config{Conn: lockPool{}, SkipPing: true}),
		&gorm.Config{DryRun: true, Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	run := func(l clause.Locking) *gorm.DB {
		var rows []lockRow
		return db.Session(&gorm.Session{}).Clauses(l).Find(&rows)
	}

	for suffix, l := range map[string]clause.Locking{
		"FOR UPDATE": {Strength: clause.LockingStrengthUpdate},
		"FOR UPDATE OF `lock_rows`": {
			Strength: clause.LockingStrengthUpdate, Table: clause.Table{Name: clause.CurrentTable}},
	} {
		tx := run(l)
		if tx.Error != nil || !strings.HasSuffix(tx.Statement.SQL.String(), suffix) {
			t.Errorf("%s: got %q, error %v", suffix, tx.Statement.SQL.String(), tx.Error)
		}
	}

	for name, l := range map[string]clause.Locking{
		"share":         {Strength: clause.LockingStrengthShare},
		"nowait":        {Strength: clause.LockingStrengthUpdate, Options: clause.LockingOptionsNoWait},
		"skip locked":   {Strength: clause.LockingStrengthUpdate, Options: clause.LockingOptionsSkipLocked},
		"no key update": {Strength: "NO KEY UPDATE"},
	} {
		if err := run(l).Error; err == nil || !strings.Contains(err.Error(), "cubrid") {
			t.Errorf("%s: expected an unsupported error, got %v", name, err)
		}
	}
}
