package data

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

type SQLiteStore struct {
	db *sql.DB
}

func NewSQLiteStore(dbPath *string) (*SQLiteStore, error) {
	path := "data/tokens.db"
	if dbPath != nil && *dbPath != "" {
		path = *dbPath
	}

	if dir := filepath.Dir(path); dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("建立資料庫目錄失敗: %w", err)
		}
	}

	dsn := fmt.Sprintf("file:%s?_journal_mode=WAL&_busy_timeout=5000", path)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(1)

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}

	store := &SQLiteStore{db: db}
	if err := store.initTable(); err != nil {
		db.Close()
		return nil, err
	}

	loaded, err := store.LoadTokens()
	if err != nil {
		db.Close()
		return nil, err
	}

	mu.Lock()
	Storage = store
	Tokens = loaded
	mu.Unlock()

	return store, nil
}

func (s *SQLiteStore) Close() error {
	return s.db.Close()
}

func (s *SQLiteStore) initTable() error {
	query := `
	CREATE TABLE IF NOT EXISTS tokens (
		token TEXT NOT NULL UNIQUE
	);`
	_, err := s.db.Exec(query)
	return err
}

func (s *SQLiteStore) Register(token string) (int64, error) {
	res, err := s.db.Exec("INSERT INTO tokens (token) VALUES (?)", token)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *SQLiteStore) UpdateToken(token string, newToken string) error {
	res, err := s.db.Exec("UPDATE tokens SET token = ? WHERE token = ?", newToken, token)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return errors.New("Cannot find this token")
	}
	return nil
}

func (s *SQLiteStore) DeleteUser(token string) error {
	res, err := s.db.Exec("DELETE FROM tokens WHERE token = ?", token)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return errors.New("Cannot find this token")
	}
	return nil
}
