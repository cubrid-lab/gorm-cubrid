//go:build integration

package integration

import (
	"fmt"
	"testing"
	"time"

	"gorm.io/gorm"
)

type limitedWrite struct {
	ID   int    `gorm:"primaryKey;autoIncrement"`
	Kind string `gorm:"size:16"`
	Name string `gorm:"size:16"`
}

// Limit and Order must decide how many and which rows an UPDATE or DELETE
// changes, and an ordered DELETE with a limit must change none.
func TestLimitedUpdateAndDelete(t *testing.T) {
	db := open(t)
	table := fmt.Sprintf("gorm_limited_%d", time.Now().UnixNano())
	if err := db.Table(table).AutoMigrate(&limitedWrite{}); err != nil {
		t.Fatalf("AutoMigrate: %v", err)
	}
	t.Cleanup(func() { db.Exec("DROP TABLE `" + table + "`") })
	tb := func() *gorm.DB { return db.Table(table) }
	rows := []limitedWrite{{Kind: "k", Name: "a"}, {Kind: "k", Name: "b"}, {Kind: "k", Name: "c"}}
	if err := tb().Create(&rows).Error; err != nil {
		t.Fatal(err)
	}
	check := func(step, want string) {
		t.Helper()
		var names []string
		if err := tb().Order("id").Pluck("name", &names).Error; err != nil {
			t.Fatal(err)
		}
		if got := fmt.Sprint(names); got != want {
			t.Fatalf("%s: rows %s, want %s", step, got, want)
		}
	}

	tx := tb().Where("kind = ?", "k").Order("id DESC").Limit(1).Update("name", "z")
	if tx.Error != nil || tx.RowsAffected != 1 {
		t.Fatalf("Update: error %v, rows %d", tx.Error, tx.RowsAffected)
	}
	check("Update", "[a b z]")

	if err := tb().Where("kind = ?", "k").Order("id").Limit(1).Delete(&limitedWrite{}).Error; err == nil {
		t.Error("ordered Delete with a limit returned no error")
	}
	check("refused Delete", "[a b z]")

	tx = tb().Where("kind = ? AND name <> ?", "k", "z").Limit(1).Delete(&limitedWrite{})
	if tx.Error != nil || tx.RowsAffected != 1 {
		t.Fatalf("Delete: error %v, rows %d", tx.Error, tx.RowsAffected)
	}
	var left int64
	if err := tb().Count(&left).Error; err != nil || left != 2 {
		t.Fatalf("after Delete: %d rows left, error %v, want 2", left, err)
	}
}
