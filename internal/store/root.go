package store

import (
	"fmt"
	"os"
	"path/filepath"
)

// Root anchors every durable file of the RSU platform under one directory.
type Root struct {
	dir string
}

// NewRoot creates the data directory and returns a rooted path helper.
func NewRoot(dir string) (*Root, error) {
	if dir == "" {
		return nil, fmt.Errorf("store root directory is required")
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(abs, 0o755); err != nil {
		return nil, err
	}
	return &Root{dir: abs}, nil
}

// Dir returns the absolute data directory.
func (r *Root) Dir() string {
	return r.dir
}

// Join resolves a relative path inside the root.
func (r *Root) Join(parts ...string) string {
	return filepath.Join(append([]string{r.dir}, parts...)...)
}
