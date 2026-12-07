package data

import (
	"crypto/subtle"
	"slices"
	"sync"

	"golang.org/x/crypto/bcrypt"
)

var (
	mu       sync.RWMutex
	Tokens   []string
	AdminKey string
	Storage  *SQLiteStore
)

func (s *SQLiteStore) LoadTokens() ([]string, error) {
	rows, err := s.db.Query("SELECT token FROM tokens")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []string
	for rows.Next() {
		var pwd string
		if err := rows.Scan(&pwd); err != nil {
			return nil, err
		}
		list = append(list, pwd)
	}
	return list, rows.Err()
}

func AdminKeyMatch(key string) bool {
	mu.RLock()
	defer mu.RUnlock()
	if AdminKey == "" {
		return false // fail-closed
	}
	return subtle.ConstantTimeCompare([]byte(key), []byte(AdminKey)) == 1
}

func findTokenIndex(rawToken string) int {
	rawBytes := []byte(rawToken)
	for i, hashed := range Tokens {
		if bcrypt.CompareHashAndPassword([]byte(hashed), rawBytes) == nil {
			return i
		}
	}
	return -1
}

func hashToken(token string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(token), bcrypt.DefaultCost)
	return string(bytes), err
}

func CheckToken(rawToken string) bool {
	mu.RLock()
	defer mu.RUnlock()

	return findTokenIndex(rawToken) != -1
}

func CheckTokenFormat(token string) bool {
	if len(token) < 10 || len(token) > 64 {
		return false
	}
	return true
}

func UpdateToken(oldToken string, newToken string) error {
	newHashed, err := hashToken(newToken)
	if err != nil {
		return err
	}

	mu.Lock()
	defer mu.Unlock()

	newIdx := findTokenIndex(newToken)
	oldIdx := findTokenIndex(oldToken)

	if oldIdx != -1 {
		oldHashed := Tokens[oldIdx]

		if newIdx != -1 && newIdx != oldIdx {
			if Storage != nil {
				if err := Storage.DeleteUser(oldHashed); err != nil {
					return err
				}
			}
			Tokens = slices.Delete(Tokens, oldIdx, oldIdx+1)
		} else {
			if Storage != nil {
				if err := Storage.UpdateToken(oldHashed, newHashed); err != nil {
					return err
				}
			}
			Tokens[oldIdx] = newHashed
		}
	} else if newIdx == -1 {
		if Storage != nil {
			if _, err := Storage.Register(newHashed); err != nil {
				return err
			}
		}
		Tokens = append(Tokens, newHashed)
	}
	return nil
}

func DeleteToken(rawToken string) error {
	mu.Lock()
	defer mu.Unlock()

	if idx := findTokenIndex(rawToken); idx != -1 {
		targetHashed := Tokens[idx]
		if Storage != nil {
			if err := Storage.DeleteUser(targetHashed); err != nil {
				return err
			}
		}
		Tokens = slices.Delete(Tokens, idx, idx+1)
	}
	return nil
}
