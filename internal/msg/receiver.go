package msg

import (
	"errors"
	"fmt"

	"v2xrsu/internal/clock"
	"v2xrsu/internal/seq"
	"v2xrsu/internal/store"
)

// ErrStaleMessage is returned when an incoming sequence number is not fresh.
var ErrStaleMessage = errors.New("message dropped as stale")

// Receiver validates incoming relayed messages against the sequence window and
// persists the accepted ones.
type Receiver struct {
	json   *store.JSONStore
	clk    clock.Clock
	window *seq.Window
}

// NewReceiver wires the receive window.
func NewReceiver(json *store.JSONStore, clk clock.Clock, window *seq.Window) *Receiver {
	r := &Receiver{json: json, clk: clk, window: window}
	r.restoreLast()
	return r
}

// Receive accepts a message when its sequence number is fresh inside the ring
// window, then persists it.
func (r *Receiver) Receive(m *Message) error {
	if m.ID == "" {
		return fmt.Errorf("received message id is required")
	}
	if !r.window.Accepts(m.Seq) {
		return ErrStaleMessage
	}
	if m.ReceivedAt.IsZero() {
		m.ReceivedAt = r.clk.Now()
	}
	if m.State == "" {
		m.State = StateBroadcast
	}
	if err := r.json.Save(receivedPath(m.ID), m); err != nil {
		return err
	}
	r.window.Note(m.Seq)
	return nil
}

// Seed advances the window without persisting (used after restart recovery).
func (r *Receiver) Seed(lastSeq uint64) {
	r.window.Set(lastSeq)
}

// restoreLast resumes the receive window from the newest persisted message so
// a restart does not re-accept old sequence numbers.
func (r *Receiver) restoreLast() {
	items, err := r.List()
	if err != nil {
		return
	}
	var last uint64
	for i := range items {
		if items[i].Seq > last {
			last = items[i].Seq
		}
	}
	if last > 0 {
		r.Seed(last)
	}
}

// List returns the accepted messages.
func (r *Receiver) List() ([]Message, error) {
	names, err := r.json.List("msg/received")
	if err != nil {
		return nil, err
	}
	out := make([]Message, 0, len(names))
	for _, name := range names {
		var m Message
		if err := r.json.Load("msg/received/"+name, &m); err != nil {
			continue
		}
		out = append(out, m)
	}
	return out, nil
}

func receivedPath(id string) string {
	return fmt.Sprintf("msg/received/%s.json", id)
}
