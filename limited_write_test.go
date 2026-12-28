package cubrid

import (
	"strings"
	"testing"

	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type limitedRow struct {
	ID   int
	Name string
}

type limitedSoftRow struct {
	ID        int
	Name      string
	DeletedAt gorm.DeletedAt
}

// A dropped LIMIT turns "change one row" into "change every matching row".
func TestLimitAndOrderOnUpdateAndDelete(t *testing.T) {
	db, err := gorm.Open(New(Config{Conn: lockPool{}, SkipPing: true}),
		&gorm.Config{DryRun: true, Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	where := func() *gorm.DB { return db.Where("name = ?", "a") }

	for name, tc := range map[string]struct {
		tx   *gorm.DB
		want string
	}{
		"update limit": {where().Model(&limitedRow{}).Limit(1).Update("name", "b"),
			"UPDATE `limited_rows` SET `name`=? WHERE name = ? LIMIT ?"},
		"update order and limit": {where().Model(&limitedRow{}).Order("id").Limit(1).Update("name", "b"),
			"UPDATE `limited_rows` SET `name`=? WHERE name = ? ORDER BY id LIMIT ?"},
		"update without limit": {where().Model(&limitedRow{}).Update("name", "b"),
			"UPDATE `limited_rows` SET `name`=? WHERE name = ?"},
		"delete limit": {where().Limit(1).Delete(&limitedRow{}),
			"DELETE FROM `limited_rows` WHERE name = ? LIMIT ?"},
		"delete order without limit": {where().Order("id").Delete(&limitedRow{}),
			"DELETE FROM `limited_rows` WHERE name = ?"},
	} {
		if tc.tx.Error != nil {
			t.Errorf("%s: %v", name, tc.tx.Error)
		}
		if got := strings.TrimSpace(tc.tx.Statement.SQL.String()); got != tc.want {
			t.Errorf("%s:\n got %q\nwant %q", name, got, tc.want)
		}
	}

	soft := where().Order("id").Limit(1).Delete(&limitedSoftRow{})
	if got := soft.Statement.SQL.String(); soft.Error != nil || !strings.HasSuffix(got, "ORDER BY id LIMIT ?") {
		t.Errorf("soft delete: got %q, error %v", got, soft.Error)
	}

	if err := where().Order("id").Limit(1).Delete(&limitedRow{}).Error; err == nil || !strings.Contains(err.Error(), "cubrid: DELETE") {
		t.Errorf("ordered delete with a limit: expected an unsupported error, got %v", err)
	}
}
