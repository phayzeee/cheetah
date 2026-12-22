package memstore

import (
	"errors"
	"strconv"
	"sync"
	"testing"

	"github.com/phayzeee/cheetah/internal/account"
)

func TestStore(t *testing.T) {
	s := New()
	a := account.Account{ID: "1", Owner: "Ali", Currency: "PKR"}

	if _, err := s.Get(t.Context(), "1"); !errors.Is(err, account.ErrNotFound) {
		t.Errorf("Get before Create: error = %v, want ErrNotFound", err)
	}
	if err := s.Create(t.Context(), a); err != nil {
		t.Fatal(err)
	}
	got, err := s.Get(t.Context(), "1")
	if err != nil || got != a {
		t.Errorf("Get = %v, %v; want %v, nil", got, err, a)
	}
	if err := s.Create(t.Context(), a); !errors.Is(err, account.ErrAlreadyExists) {
		t.Errorf("second Create: error = %v, want ErrAlreadyExists", err)
	}
}

// Run with -race: it fails there if the store's locking is removed.
func TestStoreConcurrent(t *testing.T) {
	s := New()
	var wg sync.WaitGroup
	for i := range 100 {
		wg.Go(func() {
			id := strconv.Itoa(i)
			if err := s.Create(t.Context(), account.Account{ID: id}); err != nil {
				t.Errorf("Create(%s): %v", id, err)
			}
			if _, err := s.Get(t.Context(), id); err != nil {
				t.Errorf("Get(%s): %v", id, err)
			}
		})
	}
	wg.Wait()
}
