package store

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestOpenFailsWhenParentIsFile(t *testing.T) {
	parent := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(parent, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenSQLite(filepath.Join(parent, "tokens.db")); err == nil {
		t.Fatal("expected error")
	}
}

func TestCRUD(t *testing.T) {
	db, err := OpenSQLite(filepath.Join(t.TempDir(), "nested", "tokens.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	if err := db.Insert("h1"); err != nil {
		t.Fatal(err)
	}
	if err := db.Insert("h1"); err == nil {
		t.Error("expected unique constraint error")
	}
	list, err := db.List()
	if err != nil || len(list) != 1 {
		t.Fatalf("list: %v %v", list, err)
	}
	if err := db.Delete("h1"); err != nil {
		t.Fatal(err)
	}
	if err := db.Delete("h1"); !errors.Is(err, ErrNotFound) {
		t.Errorf("delete missing: %v", err)
	}
}
