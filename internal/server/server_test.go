package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"go-proxyauth/internal/store"
	"go-proxyauth/internal/token"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

const adminKey = "admin-key"

func newTestHandler(t *testing.T, legacy ...string) http.Handler {
	t.Helper()
	gin.SetMode(gin.TestMode)
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "tokens.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	for _, raw := range legacy {
		hash, err := bcrypt.GenerateFromPassword([]byte(raw), bcrypt.MinCost)
		if err != nil {
			t.Fatal(err)
		}
		if err := db.Insert(string(hash)); err != nil {
			t.Fatal(err)
		}
	}
	tokens, err := token.NewService(db, token.WithCost(bcrypt.MinCost))
	if err != nil {
		t.Fatal(err)
	}
	return New(tokens, adminKey).Handler()
}

func call(h http.Handler, path, key string, body any) int {
	var payload []byte
	if body != nil {
		payload, _ = json.Marshal(body)
	}
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	if key != "" {
		req.Header.Set("X-Admin-Key", key)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w.Code
}

func tok(raw string) map[string]string {
	return map[string]string{"token": raw}
}

func TestLegacyTokens(t *testing.T) {
	legacy := []string{"short", strings.Repeat("x", 65), "中文令牌"}
	h := newTestHandler(t, legacy...)

	for _, raw := range legacy {
		if got := call(h, "/auth/verify", adminKey, tok(raw)); got != http.StatusOK {
			t.Errorf("verify %q: got %d", raw, got)
		}
		if got := call(h, "/admin/delete", adminKey, tok(raw)); got != http.StatusOK {
			t.Errorf("delete %q: got %d", raw, got)
		}
		if got := call(h, "/auth/verify", adminKey, tok(raw)); got != http.StatusUnauthorized {
			t.Errorf("verify deleted %q: got %d", raw, got)
		}
	}
}

func TestLifecycle(t *testing.T) {
	h := newTestHandler(t)
	raw := "valid-token-123"

	steps := []struct {
		name string
		path string
		key  string
		body any
		want int
	}{
		{"create", "/admin/create", adminKey, tok(raw), http.StatusOK},
		{"create duplicate", "/admin/create", adminKey, tok(raw), http.StatusConflict},
		{"create too short", "/admin/create", adminKey, tok("short"), http.StatusBadRequest},
		{"create blank", "/admin/create", adminKey, tok("   "), http.StatusBadRequest},
		{"create no body", "/admin/create", adminKey, nil, http.StatusBadRequest},
		{"create bad key", "/admin/create", "wrong", tok("another-token"), http.StatusUnauthorized},
		{"verify", "/auth/verify", adminKey, tok(raw), http.StatusOK},
		{"verify wrong token", "/auth/verify", adminKey, tok("wrong-token"), http.StatusUnauthorized},
		{"verify missing key", "/auth/verify", "", tok(raw), http.StatusUnauthorized},
		{"verify no body", "/auth/verify", adminKey, nil, http.StatusUnauthorized},
		{"delete", "/admin/delete", adminKey, tok(raw), http.StatusOK},
		{"delete again", "/admin/delete", adminKey, tok(raw), http.StatusNotFound},
		{"verify deleted", "/auth/verify", adminKey, tok(raw), http.StatusUnauthorized},
	}
	for _, s := range steps {
		if got := call(h, s.path, s.key, s.body); got != s.want {
			t.Errorf("%s: got %d, want %d", s.name, got, s.want)
		}
	}
}

func TestHealth(t *testing.T) {
	h := newTestHandler(t)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/health", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("health: got %d", w.Code)
	}
}
