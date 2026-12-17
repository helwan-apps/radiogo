// Package favorites persists the user's favorite stations as a JSON file.
package favorites

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"radiogo/internal/radio"
)

const fileName = "favorites.json"

// Store keeps favorites in memory and mirrors them to disk atomically.
type Store struct {
	mu    sync.RWMutex
	path  string
	items []radio.Station
}

// Open loads (or creates) the favorites file inside dir.
func Open(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create data dir: %w", err)
	}
	s := &Store{path: filepath.Join(dir, fileName)}

	data, err := os.ReadFile(s.path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return s, nil
	case err != nil:
		return nil, fmt.Errorf("read favorites: %w", err)
	}
	if len(data) > 0 {
		if err := json.Unmarshal(data, &s.items); err != nil {
			return nil, fmt.Errorf("parse %s: %w", s.path, err)
		}
	}
	return s, nil
}

// List returns a copy of all favorites, newest first.
func (s *Store) List() []radio.Station {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]radio.Station, len(s.items))
	copy(out, s.items)
	return out
}

// Add stores a station (or moves an existing one to the top).
func (s *Store) Add(st radio.Station) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	next := make([]radio.Station, 0, len(s.items)+1)
	next = append(next, st)
	for _, it := range s.items {
		if it.ID != st.ID {
			next = append(next, it)
		}
	}
	return s.commit(next)
}

// Remove deletes a station by id. Removing an unknown id is not an error.
func (s *Store) Remove(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	next := make([]radio.Station, 0, len(s.items))
	for _, it := range s.items {
		if it.ID != id {
			next = append(next, it)
		}
	}
	return s.commit(next)
}

// commit writes next to disk and only then swaps it in memory.
func (s *Store) commit(next []radio.Station) error {
	data, err := json.MarshalIndent(next, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(s.path), "favorites-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp.Name(), s.path); err != nil {
		return err
	}
	s.items = next
	return nil
}
