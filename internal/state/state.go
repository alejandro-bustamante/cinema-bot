// Package state remembers, per target date, what the last poll saw.
package state

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// Entry is the stored view of one target date.
type Entry struct {
	OnSale     bool      `json:"on_sale"`
	NotifiedAt time.Time `json:"notified_at,omitzero"`
	Count      int       `json:"count"`
}

type file struct {
	Dates map[string]Entry `json:"dates"`
}

// Store is a small JSON file with one entry per target date. A missing file is
// an empty store, not an error.
type Store struct {
	path string
	data map[string]Entry
}

// Open loads the store at path, creating an empty one if the file is absent.
func Open(path string) (*Store, error) {
	s := &Store{path: path, data: map[string]Entry{}}
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read state %s: %w", path, err)
	}
	var f file
	if err := json.Unmarshal(raw, &f); err != nil {
		return nil, fmt.Errorf("decode state %s: %w", path, err)
	}
	if f.Dates != nil {
		s.data = f.Dates
	}
	return s, nil
}

// Get returns the entry for date, or a zero Entry.
func (s *Store) Get(date string) Entry {
	return s.data[date]
}

// Put records entry for date and writes the whole file.
func (s *Store) Put(date string, entry Entry) error {
	s.data[date] = entry
	raw, err := json.MarshalIndent(file{Dates: s.data}, "", "  ")
	if err != nil {
		return fmt.Errorf("encode state: %w", err)
	}
	if dir := filepath.Dir(s.path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("create state dir %s: %w", dir, err)
		}
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, append(raw, '\n'), 0o644); err != nil {
		return fmt.Errorf("write state %s: %w", tmp, err)
	}
	if err := os.Rename(tmp, s.path); err != nil {
		return fmt.Errorf("replace state %s: %w", s.path, err)
	}
	return nil
}
