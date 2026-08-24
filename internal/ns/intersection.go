package ns

import "time"

// Intersection models a road intersection served by one or more RSUs.
type Intersection struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Area      string    `json:"area"`
	LaneCount int       `json:"lane_count"`
	CreatedAt time.Time `json:"created_at"`
}
