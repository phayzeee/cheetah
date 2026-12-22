// Package memstore keeps accounts in memory. Data is lost on restart.
package memstore

import (
	"context"
	"sync"

	"github.com/phayzeee/cheetah/internal/account"
)

// Store is safe for concurrent use.
type Store struct {
	mu       sync.RWMutex
	accounts map[string]account.Account
}

func New() *Store {
	return &Store{accounts: make(map[string]account.Account)}
}

// Create saves a, or returns account.ErrAlreadyExists if its ID is taken.
func (s *Store) Create(_ context.Context, a account.Account) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.accounts[a.ID]; ok {
		return account.ErrAlreadyExists
	}
	s.accounts[a.ID] = a
	return nil
}

// Get returns the account with the given ID, or account.ErrNotFound.
func (s *Store) Get(_ context.Context, id string) (account.Account, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	a, ok := s.accounts[id]
	if !ok {
		return account.Account{}, account.ErrNotFound
	}
	return a, nil
}
