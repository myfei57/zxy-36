package broadcast

import (
	"errors"
	"sort"
	"sync"

	"v2xrsu/internal/msg"
)

// ErrQueueFull is returned when a push exceeds the queue capacity.
var ErrQueueFull = errors.New("broadcast queue is full")

// Queue is a capacity-bounded priority queue, highest priority first.
type Queue struct {
	mu       sync.Mutex
	capacity int
	items    []*msg.Message
}

// NewQueue creates a bounded priority queue.
func NewQueue(capacity int) *Queue {
	if capacity <= 0 {
		capacity = 16
	}
	return &Queue{capacity: capacity}
}

// Capacity returns the bound.
func (q *Queue) Capacity() int {
	return q.capacity
}

// Len returns the queued count.
func (q *Queue) Len() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.items)
}

// Has reports whether id is queued.
func (q *Queue) Has(id string) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.indexOf(id) >= 0
}

// MinPriority returns the priority of the least important queued message.
func (q *Queue) MinPriority() msg.Priority {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.items) == 0 {
		return 0
	}
	return q.items[len(q.items)-1].Priority
}

// Push inserts a message and re-sorts so the highest priority is first.
func (q *Queue) Push(m *msg.Message) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.items) >= q.capacity {
		return ErrQueueFull
	}
	q.items = append(q.items, m)
	q.sortLocked()
	return nil
}

// Dequeue removes and returns the highest-priority message.
func (q *Queue) Dequeue() (*msg.Message, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.items) == 0 {
		return nil, false
	}
	m := q.items[0]
	q.items = q.items[1:]
	return m, true
}

// DequeueMin removes and returns the lowest-priority message. The queue is
// kept highest-priority first, so the least important message is the tail.
func (q *Queue) DequeueMin() (*msg.Message, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.items) == 0 {
		return nil, false
	}
	last := len(q.items) - 1
	m := q.items[last]
	q.items = q.items[:last]
	return m, true
}

// DequeueID removes a message by id.
func (q *Queue) DequeueID(id string) (*msg.Message, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	index := q.indexOf(id)
	if index < 0 {
		return nil, false
	}
	m := q.items[index]
	q.items = append(q.items[:index], q.items[index+1:]...)
	return m, true
}

// Peek returns a copy of the queue, highest priority first.
func (q *Queue) Peek() []*msg.Message {
	q.mu.Lock()
	defer q.mu.Unlock()
	return append([]*msg.Message(nil), q.items...)
}

func (q *Queue) indexOf(id string) int {
	for i, m := range q.items {
		if m.ID == id {
			return i
		}
	}
	return -1
}

func (q *Queue) sortLocked() {
	sort.SliceStable(q.items, func(i, j int) bool {
		return q.items[i].Priority > q.items[j].Priority
	})
}
