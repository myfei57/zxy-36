package seq

// Report summarizes allocator and window state for the console.
type Report struct {
	Next  uint64 `json:"next"`
	Last  uint64 `json:"last"`
	Space uint64 `json:"space"`
}

// BuildReport renders a compact status snapshot.
func BuildReport(alloc *Allocator, window *Window) Report {
	return Report{Next: alloc.Current(), Last: window.Last(), Space: MaxSeq}
}
