package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"go-proxyauth/internal/data"
	"golang.org/x/crypto/bcrypt"
)

func TestLegacyTokenAuthAndDelete(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tokens.db")
	store, err := data.NewSQLiteStore(&path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	data.AdminKey = "admin-key"
	tokens := []string{"short", strings.Repeat("x", 65), "中文令牌"}
	for _, token := range tokens {
		hash, err := bcrypt.GenerateFromPassword([]byte(token), bcrypt.MinCost)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := store.Register(string(hash)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := store.LoadTokens(); err != nil {
		t.Fatal(err)
	}
	router, err := Router()
	if err != nil {
		t.Fatal(err)
	}
	request := func(path, key, token string) int {
		payload, _ := json.Marshal(map[string]string{"token": token})
		req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		if key != "" {
			req.Header.Set("X-Admin-Key", key)
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		return w.Code
	}
	for _, token := range tokens {
		if got := request("/auth/auth", "admin-key", token); got != http.StatusOK {
			t.Errorf("auth %q: got %d", token, got)
		}
		if got := request("/admin/delete", "admin-key", token); got != http.StatusOK {
			t.Errorf("delete %q: got %d", token, got)
		}
		if got := request("/auth/auth", "admin-key", token); got != http.StatusUnauthorized {
			t.Errorf("deleted auth %q: got %d", token, got)
		}
	}
	if got := request("/auth/auth", "admin-key", "wrong"); got != http.StatusUnauthorized {
		t.Errorf("wrong token: %d", got)
	}
	if got := request("/auth/auth", "", "wrong"); got != http.StatusUnauthorized {
		t.Errorf("missing key: %d", got)
	}
	req := httptest.NewRequest(http.MethodPost, "/auth/auth", nil)
	req.Header.Set("X-Admin-Key", "admin-key")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("empty body: %d", w.Code)
	}
}
