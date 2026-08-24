package store

import (
	"fmt"
	"os"
	"path/filepath"
)

// FileStore writes files atomically inside a Root.
type FileStore struct {
	root *Root
}

// NewFileStore wraps a Root with file helpers.
func NewFileStore(root *Root) *FileStore {
	return &FileStore{root: root}
}

// Root exposes the underlying data root.
func (f *FileStore) Root() *Root {
	return f.root
}

// WriteFile persists data through a temporary file and rename so readers never
// observe a half-written record.
func (f *FileStore) WriteFile(rel string, data []byte) error {
	if err := validateRel(rel); err != nil {
		return err
	}
	target := f.root.Join(rel)
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	tmp := target + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, target)
}

// ReadFile returns the bytes stored at rel.
func (f *FileStore) ReadFile(rel string) ([]byte, error) {
	if err := validateRel(rel); err != nil {
		return nil, err
	}
	data, err := os.ReadFile(f.root.Join(rel))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, os.ErrNotExist
		}
		return nil, err
	}
	return data, nil
}

// Exists reports whether rel currently exists.
func (f *FileStore) Exists(rel string) bool {
	if err := validateRel(rel); err != nil {
		return false
	}
	_, err := os.Stat(f.root.Join(rel))
	return err == nil
}

// Remove deletes rel when present.
func (f *FileStore) Remove(rel string) error {
	if err := validateRel(rel); err != nil {
		return err
	}
	err := os.Remove(f.root.Join(rel))
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// List returns the file names directly inside rel (no recursion).
func (f *FileStore) List(rel string) ([]string, error) {
	if err := validateRel(rel); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(f.root.Join(rel))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			names = append(names, entry.Name())
		}
	}
	return names, nil
}

func validateRel(rel string) error {
	if rel == "" {
		return fmt.Errorf("relative path is required")
	}
	if filepath.IsAbs(rel) {
		return fmt.Errorf("absolute path not allowed: %s", rel)
	}
	return nil
}
