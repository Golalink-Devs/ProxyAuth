package data

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStorageFailure(t *testing.T) {
	parent := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(parent, []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(parent, "tokens.db")
	if _, err := NewSQLiteStore(&path); err == nil {
		t.Fatal("expected initialization error")
	}
	mu.Lock()
	oldStorage := Storage
	Storage = nil
	mu.Unlock()
	t.Cleanup(func() { mu.Lock(); Storage = oldStorage; mu.Unlock() })
	if err := UpdateToken("", "test-token"); err == nil {
		t.Error("expected uninitialized storage error")
	}
	if err := DeleteToken("test-token"); err == nil {
		t.Error("expected uninitialized storage error")
	}
}
