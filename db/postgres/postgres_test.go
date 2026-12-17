package postgres

import (
	"testing"

	"github.com/golang-migrate/migrate/v4/source/iofs"
	db "github.com/rahamatj/murmur/db/migrations"
)

func TestEmbeddedMigrationSource(t *testing.T) {
	src, err := iofs.New(db.Migrations, ".")
	if err != nil {
		t.Fatal(err)
	}

	version, err := src.First()
	if err != nil {
		t.Fatal(err)
	}
	if version != 1 {
		t.Fatalf("first migration version = %d, want 1", version)
	}
}
