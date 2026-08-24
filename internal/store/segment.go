package store

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

// SegmentStore appends newline-delimited rows to segment files.
type SegmentStore struct {
	file *FileStore
}

// NewSegmentStore wraps a FileStore with append-only segment helpers.
func NewSegmentStore(file *FileStore) *SegmentStore {
	return &SegmentStore{file: file}
}

// Append writes rows at the end of rel.
func (s *SegmentStore) Append(rel string, rows []string) error {
	if err := validateRel(rel); err != nil {
		return err
	}
	target := s.file.Root().Join(rel)
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	writer := bufio.NewWriter(f)
	for _, row := range rows {
		if !strings.HasSuffix(row, "\n") {
			row += "\n"
		}
		if _, err := writer.WriteString(row); err != nil {
			return err
		}
	}
	return writer.Flush()
}

// Read returns all non-empty rows stored in rel.
func (s *SegmentStore) Read(rel string) ([]string, error) {
	data, err := s.file.ReadFile(rel)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var rows []string
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSuffix(line, "\r")
		if line != "" {
			rows = append(rows, line)
		}
	}
	return rows, nil
}

// Count returns the number of rows in rel.
func (s *SegmentStore) Count(rel string) (int, error) {
	rows, err := s.Read(rel)
	if err != nil {
		return 0, err
	}
	return len(rows), nil
}

// Delete removes the segment when present.
func (s *SegmentStore) Delete(rel string) error {
	if s.file.Exists(rel) {
		return s.file.Remove(rel)
	}
	return nil
}
