package token

import (
	"errors"
	"sync"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

type memStore struct {
	mu      sync.Mutex
	hashes  map[string]struct{}
	failErr error
}

func newMemStore() *memStore {
	return &memStore{hashes: map[string]struct{}{}}
}

func (m *memStore) List() ([]string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]string, 0, len(m.hashes))
	for h := range m.hashes {
		out = append(out, h)
	}
	return out, nil
}

func (m *memStore) Insert(h string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.failErr != nil {
		return m.failErr
	}
	m.hashes[h] = struct{}{}
	return nil
}

func (m *memStore) Delete(h string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.failErr != nil {
		return m.failErr
	}
	delete(m.hashes, h)
	return nil
}

func newService(t *testing.T, st Store) *Service {
	t.Helper()
	s, err := NewService(st, WithCost(bcrypt.MinCost))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestServiceLifecycle(t *testing.T) {
	st := newMemStore()
	s := newService(t, st)
	raw := "valid-token-123"

	if err := s.Create("short"); !errors.Is(err, ErrInvalidFormat) {
		t.Errorf("short: %v", err)
	}
	if err := s.Create(raw); err != nil {
		t.Fatal(err)
	}
	if err := s.Create(raw); !errors.Is(err, ErrExists) {
		t.Errorf("duplicate: %v", err)
	}
	if !s.Verify(raw) {
		t.Error("verify after create")
	}

	reloaded := newService(t, st)
	if !reloaded.Verify(raw) {
		t.Error("verify after reload")
	}

	if err := s.Delete(raw); err != nil {
		t.Fatal(err)
	}
	if s.Verify(raw) {
		t.Error("verify after delete")
	}
	if err := s.Delete(raw); !errors.Is(err, ErrNotFound) {
		t.Errorf("delete missing: %v", err)
	}
}

func TestStoreFailureKeepsState(t *testing.T) {
	st := newMemStore()
	s := newService(t, st)
	raw := "valid-token-123"
	if err := s.Create(raw); err != nil {
		t.Fatal(err)
	}

	st.failErr = errors.New("disk full")
	if err := s.Create("another-token-1"); err == nil {
		t.Error("expected create failure")
	}
	if s.Verify("another-token-1") {
		t.Error("failed create must not be verifiable")
	}
	if err := s.Delete(raw); err == nil {
		t.Error("expected delete failure")
	}
	if !s.Verify(raw) {
		t.Error("failed delete must keep token")
	}
}

func TestVerifyRejectsOversized(t *testing.T) {
	s := newService(t, newMemStore())
	long := make([]byte, maxBcryptLen+1)
	if s.Verify(string(long)) || s.Verify("") {
		t.Error("expected rejection")
	}
}
