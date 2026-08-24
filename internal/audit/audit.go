package audit

import (
	"fmt"
	"sort"
	"sync"

	"v2xrsu/internal/clock"
	"v2xrsu/internal/store"
)

const eventLog = "audit/events.log"

// Service appends operation records to the audit segment and reads them back.
type Service struct {
	mu  sync.Mutex
	seg *store.SegmentStore
	clk clock.Clock
}

// NewService wires the audit log to a segment store.
func NewService(seg *store.SegmentStore, clk clock.Clock) *Service {
	return &Service{seg: seg, clk: clk}
}

// Record persists one event and returns it.
func (s *Service) Record(kind, detail string) (Event, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ev := NewEvent(kind, detail, s.clk.Now())
	row, err := MarshalRow(ev)
	if err != nil {
		return Event{}, err
	}
	if err := s.seg.Append(eventLog, []string{row}); err != nil {
		return Event{}, fmt.Errorf("persist audit event: %w", err)
	}
	return ev, nil
}

// Recent returns the newest events, newest first.
func (s *Service) Recent(limit int) ([]Event, error) {
	rows, err := s.seg.Read(eventLog)
	if err != nil {
		return nil, err
	}
	out := make([]Event, 0, len(rows))
	for _, row := range rows {
		ev, err := ParseRow(row)
		if err != nil {
			continue
		}
		out = append(out, ev)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].OccurredAt.After(out[j].OccurredAt) })
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// Count returns the number of recorded events.
func (s *Service) Count() (int, error) {
	return s.seg.Count(eventLog)
}
