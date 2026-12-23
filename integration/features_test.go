//go:build integration

package integration

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type indexed struct {
	ID    int    `gorm:"primaryKey;autoIncrement"`
	Code  string `gorm:"size:32;uniqueIndex"`
	Label string `gorm:"size:64;index"`
	Small int16
	Big   int64
	Price float64
	Note  *string `gorm:"size:100"`
	At    time.Time
}

func TestVerifyIntrospection(t *testing.T) {
	db := open(t)
	table := fmt.Sprintf("gorm_intro_%d", time.Now().UnixNano())
	defer db.Exec("DROP TABLE IF EXISTS `" + table + "`")
	for i := 0; i < 3; i++ {
		if err := db.Table(table).AutoMigrate(&indexed{}); err != nil {
			t.Fatalf("AutoMigrate pass %d: %v", i+1, err)
		}
	}
	m := db.Table(table).Migrator()
	if !m.HasTable(table) {
		t.Error("HasTable = false")
	}
	for _, c := range []string{"ID", "Code", "label", "Note"} {
		if !db.Migrator().HasColumn(table, c) && !db.Table(table).Migrator().HasColumn(&indexed{}, c) {
			t.Errorf("HasColumn(%s) = false", c)
		}
	}
	if m.HasColumn(&indexed{}, "nope") {
		t.Error("HasColumn(nope) = true")
	}
	types, err := m.ColumnTypes(&indexed{})
	if err != nil {
		t.Fatalf("ColumnTypes: %v", err)
	}
	for _, c := range types {
		length, hasLength := c.Length()
		nullable, _ := c.Nullable()
		pk, _ := c.PrimaryKey()
		ai, _ := c.AutoIncrement()
		t.Logf("column %s type=%s len=%d/%v nullable=%v pk=%v ai=%v", c.Name(), c.DatabaseTypeName(), length, hasLength, nullable, pk, ai)
	}
	if len(types) != 8 {
		t.Errorf("ColumnTypes returned %d columns, want 8", len(types))
	}
	var indexes []string
	db.Raw("SELECT index_name FROM db_index WHERE class_name = ?", table).Scan(&indexes)
	t.Logf("indexes: %v", indexes)
	for _, name := range indexes {
		if !m.HasIndex(&indexed{}, name) {
			t.Errorf("HasIndex(%s) = false", name)
		}
	}
	if m.HasIndex(&indexed{}, "nope") {
		t.Error("HasIndex(nope) = true")
	}
}

type upserted struct {
	ID   int    `gorm:"primaryKey;autoIncrement"`
	Code string `gorm:"size:32;unique"`
	Name string `gorm:"size:64"`
}

func TestVerifyUpsert(t *testing.T) {
	db := open(t)
	table := fmt.Sprintf("gorm_upsert_%d", time.Now().UnixNano())
	if err := db.Table(table).AutoMigrate(&upserted{}); err != nil {
		t.Fatalf("AutoMigrate: %v", err)
	}
	defer db.Exec("DROP TABLE `" + table + "`")
	tb := func() *gorm.DB { return db.Table(table) }
	check := func(step, want string) {
		t.Helper()
		var rows []upserted
		if err := tb().Order("code").Find(&rows).Error; err != nil {
			t.Fatal(err)
		}
		got := ""
		for _, r := range rows {
			got += r.Code + "=" + r.Name + ";"
		}
		if got != want {
			t.Errorf("%s: rows %q, want %q", step, got, want)
		}
	}
	first := upserted{Code: "a", Name: "one"}
	if err := tb().Create(&first).Error; err != nil {
		t.Fatal(err)
	}
	if err := tb().Clauses(clause.OnConflict{DoNothing: true}).Create(&upserted{Code: "a", Name: "two"}).Error; err != nil {
		t.Errorf("DoNothing: %v", err)
	}
	check("DoNothing", "a=one;")
	err := tb().Clauses(clause.OnConflict{DoUpdates: clause.AssignmentColumns([]string{"name"})}).
		Create(&[]upserted{{Code: "a", Name: "three"}, {Code: "b", Name: "bee"}}).Error
	if err != nil {
		t.Errorf("DoUpdates: %v", err)
	}
	check("DoUpdates", "a=three;b=bee;")
	if err := tb().Clauses(clause.OnConflict{UpdateAll: true}).Create(&upserted{Code: "b", Name: "all"}).Error; err != nil {
		t.Errorf("UpdateAll: %v", err)
	}
	check("UpdateAll", "a=three;b=all;")
	first.Name = "saved"
	if err := tb().Save(&first).Error; err != nil {
		t.Errorf("Save: %v", err)
	}
	if err := tb().Save(&upserted{ID: 9000, Code: "c", Name: "new"}).Error; err != nil {
		t.Errorf("Save of a missing key: %v", err)
	}
	check("Save", "a=saved;b=all;c=new;")
}

type vOwner struct {
	ID   int `gorm:"primaryKey;autoIncrement"`
	Pets []vPet
}

type vPet struct {
	ID       int `gorm:"primaryKey;autoIncrement"`
	VOwnerID int
	Name     string `gorm:"size:32"`
}

func TestVerifyAssociationSave(t *testing.T) {
	db := open(t)
	_ = db.Migrator().DropTable(&vPet{}, &vOwner{})
	if err := db.AutoMigrate(&vOwner{}, &vPet{}); err != nil {
		t.Fatalf("AutoMigrate: %v", err)
	}
	defer func() { _ = db.Migrator().DropTable(&vPet{}, &vOwner{}) }()
	o := vOwner{Pets: []vPet{{Name: "a"}, {Name: "b"}}}
	if err := db.Create(&o).Error; err != nil {
		t.Fatalf("Create with association: %v", err)
	}
	if err := db.Save(&o).Error; err != nil {
		t.Fatalf("Save with association: %v", err)
	}
	var n int64
	db.Model(&vPet{}).Where("v_owner_id = ?", o.ID).Count(&n)
	if n != 2 {
		t.Errorf("pets = %d, want 2", n)
	}
}

func TestVerifyLockingAndSavepoints(t *testing.T) {
	db := open(t)
	table := newTable(t, db)
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Table(table).Create(&liveUser{Name: "outer"}).Error; err != nil {
			return err
		}
		for _, l := range []clause.Locking{
			{Strength: clause.LockingStrengthUpdate},
			{Strength: clause.LockingStrengthUpdate, Table: clause.Table{Name: clause.CurrentTable}},
		} {
			var rows []liveUser
			if err := tx.Table(table).Clauses(l).Find(&rows).Error; err != nil {
				t.Errorf("lock %+v: %v", l, err)
			}
		}
		inner := errors.New("inner")
		if err := tx.Transaction(func(tx2 *gorm.DB) error {
			if err := tx2.Table(table).Create(&liveUser{Name: "inner"}).Error; err != nil {
				return err
			}
			return inner
		}); !errors.Is(err, inner) {
			return fmt.Errorf("nested rollback: %w", err)
		}
		return tx.Transaction(func(tx2 *gorm.DB) error {
			return tx2.Table(table).Create(&liveUser{Name: "second"}).Error
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	open(t).Table(table).Order("id").Pluck("name", &names)
	if fmt.Sprint(names) != "[outer second]" {
		t.Errorf("rows = %v", names)
	}
}
