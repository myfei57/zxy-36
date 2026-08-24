package store

import (
	"encoding/json"
	"fmt"
	"os"
)

// JSONStore persists and loads JSON documents through the FileStore.
type JSONStore struct {
	file *FileStore
}

// NewJSONStore wraps a FileStore with JSON helpers.
func NewJSONStore(file *FileStore) *JSONStore {
	return &JSONStore{file: file}
}

// Save encodes v and writes it atomically.
func (s *JSONStore) Save(rel string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Errorf("encode %s: %w", rel, err)
	}
	return s.file.WriteFile(rel, data)
}

// Load decodes rel into v.
func (s *JSONStore) Load(rel string, v any) error {
	data, err := s.file.ReadFile(rel)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("decode %s: %w", rel, err)
	}
	return nil
}

// Exists reports whether the document exists.
func (s *JSONStore) Exists(rel string) bool {
	return s.file.Exists(rel)
}

// Remove deletes the document when present.
func (s *JSONStore) Remove(rel string) error {
	return s.file.Remove(rel)
}

// List returns the JSON file names under rel.
func (s *JSONStore) List(rel string) ([]string, error) {
	return s.file.List(rel)
}

// IsNotExist reports whether err represents a missing document.
func IsNotExist(err error) bool {
	return err == os.ErrNotExist
}
