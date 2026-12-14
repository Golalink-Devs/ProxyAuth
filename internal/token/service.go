package token

import (
	"crypto/sha256"
	"errors"
	"sync"

	"golang.org/x/crypto/bcrypt"
)

const (
	MinLength    = 10
	MaxLength    = 64
	maxBcryptLen = 72
)

var (
	ErrInvalidFormat = errors.New("token length must be between 10 and 64 bytes")
	ErrExists        = errors.New("token already exists")
	ErrNotFound      = errors.New("token does not exist")
)

type Store interface {
	List() ([]string, error)
	Insert(hash string) error
	Delete(hash string) error
}

type fingerprint [sha256.Size]byte

type Service struct {
	store Store
	cost  int

	writeMu sync.Mutex

	mu     sync.RWMutex
	hashes map[string]struct{}
	cache  map[fingerprint]string
}

type Option func(*Service)

func WithCost(cost int) Option {
	return func(s *Service) { s.cost = cost }
}

func NewService(store Store, opts ...Option) (*Service, error) {
	list, err := store.List()
	if err != nil {
		return nil, err
	}
	s := &Service{
		store:  store,
		cost:   bcrypt.DefaultCost,
		hashes: make(map[string]struct{}, len(list)),
		cache:  make(map[fingerprint]string),
	}
	for _, opt := range opts {
		opt(s)
	}
	for _, h := range list {
		s.hashes[h] = struct{}{}
	}
	return s, nil
}

func ValidFormat(raw string) bool {
	return len(raw) >= MinLength && len(raw) <= MaxLength
}

func (s *Service) Verify(raw string) bool {
	_, ok := s.lookup(raw)
	return ok
}

func (s *Service) Create(raw string) error {
	if !ValidFormat(raw) {
		return ErrInvalidFormat
	}

	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	if _, ok := s.lookup(raw); ok {
		return ErrExists
	}
	b, err := bcrypt.GenerateFromPassword([]byte(raw), s.cost)
	if err != nil {
		return err
	}
	hash := string(b)
	if err := s.store.Insert(hash); err != nil {
		return err
	}

	s.mu.Lock()
	s.hashes[hash] = struct{}{}
	s.cache[sha256.Sum256([]byte(raw))] = hash
	s.mu.Unlock()
	return nil
}

func (s *Service) Delete(raw string) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	hash, ok := s.lookup(raw)
	if !ok {
		return ErrNotFound
	}
	if err := s.store.Delete(hash); err != nil {
		return err
	}

	s.mu.Lock()
	delete(s.hashes, hash)
	for fp, h := range s.cache {
		if h == hash {
			delete(s.cache, fp)
		}
	}
	s.mu.Unlock()
	return nil
}

func (s *Service) lookup(raw string) (string, bool) {
	if raw == "" || len(raw) > maxBcryptLen {
		return "", false
	}
	fp := fingerprint(sha256.Sum256([]byte(raw)))

	s.mu.RLock()
	if h, ok := s.cache[fp]; ok {
		if _, live := s.hashes[h]; live {
			s.mu.RUnlock()
			return h, true
		}
	}
	candidates := make([]string, 0, len(s.hashes))
	for h := range s.hashes {
		candidates = append(candidates, h)
	}
	s.mu.RUnlock()

	for _, h := range candidates {
		if bcrypt.CompareHashAndPassword([]byte(h), []byte(raw)) != nil {
			continue
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		if _, live := s.hashes[h]; !live {
			return "", false
		}
		s.cache[fp] = h
		return h, true
	}
	return "", false
}
