package relay

import (
	"sort"

	"v2xrsu/internal/msg"
)

// SortRelayed orders relayed messages for the downstream OBU by their source
// event time, so peer clock skew cannot reorder the events.
func SortRelayed(msgs []*msg.Message) {
	sort.SliceStable(msgs, func(i, j int) bool {
		return msg.OrderKey(msgs[i]).Before(msg.OrderKey(msgs[j]))
	})
}

// SortReceived orders the OBU-side message list by source event time.
func (s *Service) SortReceived(msgs []*msg.Message) {
	SortRelayed(msgs)
}
