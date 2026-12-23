// Package planner implements time arithmetic for the study schedule.
package planner

import (
	"slices"
	"time"
)

type Interval struct {
	ID         int
	Start, End time.Time
}

type Block struct {
	Title      string
	TaskID     int
	Start, End time.Time
	PinID      int
}

func (b Block) Minutes() int {
	return int(b.End.Sub(b.Start) / time.Minute)
}

// Attribute each whole minute to the part where it finishes. Splitting
// at a historical time-zone boundary with seconds must preserve the total.
func (b Block) MinutesInPart(start, end time.Time) int {
	return int(end.Sub(b.Start)/time.Minute - start.Sub(b.Start)/time.Minute)
}

// MergeWindows combines adjacent or overlapping windows without mutating the input.
func MergeWindows(availability []Interval) []Interval {
	windows := slices.Clone(availability)
	slices.SortFunc(windows, func(a, b Interval) int { return a.Start.Compare(b.Start) })
	merged := windows[:0]
	for _, window := range windows {
		if !window.Start.Before(window.End) {
			continue
		}
		if n := len(merged); n > 0 && !window.Start.After(merged[n-1].End) {
			if window.End.After(merged[n-1].End) {
				merged[n-1].End = window.End
			}
			continue
		}
		merged = append(merged, window)
	}
	return merged
}

// UnworkedWindows subtracts completed blocks sorted by start time.
func UnworkedWindows(availability []Interval, history []Block) []Interval {
	if len(history) == 0 {
		return availability
	}
	var available []Interval
	first := 0
	for _, window := range MergeWindows(availability) {
		start := window.Start
		for first < len(history) {
			done := history[first]
			if !done.End.After(start) {
				first++
				continue
			}
			if !done.Start.Before(window.End) {
				break
			}
			if done.Start.After(start) {
				available = append(available, Interval{Start: start, End: done.Start})
			}
			start = done.End
			if !start.Before(window.End) {
				break
			}
			first++
		}
		if start.Before(window.End) {
			available = append(available, Interval{Start: start, End: window.End})
		}
	}
	return available
}
