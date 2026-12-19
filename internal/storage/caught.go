package storage

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

type CaughtStore struct {
	FilePath string
	Caught   map[int]bool
	mu       sync.RWMutex
}

func NewCaughtStore(dataDir string) (*CaughtStore, error) {
	store := &CaughtStore{
		FilePath: filepath.Join(dataDir, "caught.json"),
		Caught:   make(map[int]bool),
	}

	if err := store.Load(); err != nil {
		return nil, err
	}

	return store, nil
}

func (s *CaughtStore) Load() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := os.ReadFile(s.FilePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	var caught map[int]bool
	if err := json.Unmarshal(data, &caught); err != nil {
		return err
	}

	if caught == nil {
		caught = make(map[int]bool)
	}

	s.Caught = caught
	return nil
}

func (s *CaughtStore) Save() error {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if err := os.MkdirAll(filepath.Dir(s.FilePath), 0755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(s.Caught, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(s.FilePath, data, 0644)
}

func (s *CaughtStore) IsCaught(id int) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.Caught[id]
}

func (s *CaughtStore) SetCaught(id int, caught bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if caught {
		s.Caught[id] = true
	} else {
		delete(s.Caught, id)
	}

	if err := os.MkdirAll(filepath.Dir(s.FilePath), 0755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(s.Caught, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(s.FilePath, data, 0644)
}

func (s *CaughtStore) GetAll() []int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	ids := make([]int, 0, len(s.Caught))

	for id, caught := range s.Caught {
		if caught {
			ids = append(ids, id)
		}
	}

	return ids
}
