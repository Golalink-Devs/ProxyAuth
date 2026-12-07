package data

import (
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"slices"
	"sync"

	"golang.org/x/crypto/bcrypt"
)

type tokenIndex struct {
	mu sync.RWMutex
	m  map[[32]byte]string
}

func (t *tokenIndex) get(fp [32]byte) (string, bool) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	h, ok := t.m[fp]
	return h, ok
}

func (t *tokenIndex) put(fp [32]byte, hashed string) {
	t.mu.Lock()
	t.m[fp] = hashed
	t.mu.Unlock()
}

func (t *tokenIndex) prune(live map[string]struct{}) {
	t.mu.Lock()
	for fp, h := range t.m {
		if _, ok := live[h]; !ok {
			delete(t.m, fp)
		}
	}
	t.mu.Unlock()
}

var (
	mu       sync.RWMutex
	Tokens   []string
	AdminKey string
	Storage  *SQLiteStore

	live     = make(map[string]struct{})
	tokenIdx = tokenIndex{m: make(map[[32]byte]string)}
)

func fingerprint(token string) [32]byte {
	return sha256.Sum256([]byte(token))
}

func rebuildLocked() {
	live = make(map[string]struct{}, len(Tokens))
	for _, h := range Tokens {
		live[h] = struct{}{}
	}
	tokenIdx.prune(live)
}
func (s *SQLiteStore) LoadTokens() ([]string, error) {
	mu.Lock()
	defer mu.Unlock()

	rows, err := s.db.Query("SELECT token FROM tokens")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []string
	for rows.Next() {
		var h string
		if err := rows.Scan(&h); err != nil {
			return nil, err
		}
		list = append(list, h)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	Tokens = slices.Clone(list)
	rebuildLocked()

	return slices.Clone(list), nil
}
func AdminKeyMatch(key string) bool {
	mu.RLock()
	admin := AdminKey
	mu.RUnlock()

	if admin == "" {
		return false
	}

	a := sha256.Sum256([]byte(key))
	b := sha256.Sum256([]byte(admin))
	return subtle.ConstantTimeCompare(a[:], b[:]) == 1
}

func findTokenIndex(list []string, rawToken string) int {
	rawBytes := []byte(rawToken)
	for i, hashed := range list {
		if bcrypt.CompareHashAndPassword([]byte(hashed), rawBytes) == nil {
			return i
		}
	}
	return -1
}

func locateLocked(rawToken string) int {
	fp := fingerprint(rawToken)

	if h, ok := tokenIdx.get(fp); ok {
		if i := slices.Index(Tokens, h); i != -1 {
			return i
		}
	}

	i := findTokenIndex(Tokens, rawToken)
	if i != -1 {
		tokenIdx.put(fp, Tokens[i])
	}
	return i
}

func hashToken(token string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(token), bcrypt.DefaultCost)
	return string(b), err
}

func CheckToken(rawToken string) bool {
	// bcrypt can only create hashes for tokens up to 72 bytes.
	// Do not apply the stricter creation policy to existing tokens.
	if rawToken == "" || len(rawToken) > 72 {
		return false
	}

	fp := fingerprint(rawToken)

	mu.RLock()
	if h, ok := tokenIdx.get(fp); ok {
		if _, alive := live[h]; alive {
			mu.RUnlock()
			return true
		}
	}
	snapshot := slices.Clone(Tokens)
	mu.RUnlock()

	i := findTokenIndex(snapshot, rawToken)
	if i == -1 {
		return false
	}
	h := snapshot[i]

	mu.RLock()
	defer mu.RUnlock()
	if _, alive := live[h]; !alive {
		return false
	}
	tokenIdx.put(fp, h)
	return true
}

func CheckTokenFormat(token string) bool {
	return len(token) >= 10 && len(token) <= 64
}

func UpdateToken(oldToken string, newToken string) error {
	newHashed, err := hashToken(newToken)
	if err != nil {
		return err
	}

	mu.Lock()
	defer mu.Unlock()
	defer rebuildLocked()

	if Storage == nil {
		return errors.New("token storage is not initialized")
	}

	newIdx := locateLocked(newToken)
	oldIdx := locateLocked(oldToken)

	switch {
	case oldIdx != -1 && newIdx != -1 && newIdx != oldIdx:
		if Storage != nil {
			if err := Storage.DeleteUser(Tokens[oldIdx]); err != nil {
				return err
			}
		}
		Tokens = slices.Delete(slices.Clone(Tokens), oldIdx, oldIdx+1)

	case oldIdx != -1:
		if Storage != nil {
			if err := Storage.UpdateToken(Tokens[oldIdx], newHashed); err != nil {
				return err
			}
		}
		next := slices.Clone(Tokens)
		next[oldIdx] = newHashed
		Tokens = next
		tokenIdx.put(fingerprint(newToken), newHashed)

	case newIdx == -1:
		if Storage != nil {
			if _, err := Storage.Register(newHashed); err != nil {
				return err
			}
		}
		Tokens = append(slices.Clone(Tokens), newHashed)
		tokenIdx.put(fingerprint(newToken), newHashed)
	}

	return nil
}

func DeleteToken(rawToken string) error {
	mu.Lock()
	defer mu.Unlock()

	if Storage == nil {
		return errors.New("token storage is not initialized")
	}

	idx := locateLocked(rawToken)
	if idx == -1 {
		return nil
	}

	if Storage != nil {
		if err := Storage.DeleteUser(Tokens[idx]); err != nil {
			return err
		}
	}

	Tokens = slices.Delete(slices.Clone(Tokens), idx, idx+1)
	rebuildLocked()

	return nil
}
