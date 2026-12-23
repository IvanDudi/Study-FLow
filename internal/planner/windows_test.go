package planner

import (
	"testing"
	"time"
)

func TestWindowsAcrossMidnight(t *testing.T) {
	start := time.Date(2028, 2, 29, 23, 30, 0, 0, time.UTC)
	mid := start.Add(30 * time.Minute)
	end := mid.Add(time.Hour)
	windows := []Interval{{Start: mid, End: end}, {Start: start, End: mid}, {Start: end, End: start}}
	done := Block{Start: mid.Add(-10 * time.Minute), End: mid.Add(20 * time.Minute)}
	free := UnworkedWindows(windows, []Block{{Start: start.Add(-time.Hour), End: start}, done, {Start: end, End: end.Add(time.Minute)}})
	if len(free) != 2 || free[0].Start != start || free[0].End != done.Start || free[1].Start != done.End || free[1].End != end || windows[0].Start != mid {
		t.Fatalf("gaps: %v", free)
	}
	if done.Minutes() != 30 || done.MinutesInPart(mid, done.End) != 20 {
		t.Fatal("incorrect split")
	}
}

func TestBlockSpanningWindows(t *testing.T) {
	at := func(m int64) time.Time { return time.Unix(m*60, 0) }
	windows := []Interval{{Start: at(0), End: at(5)}, {Start: at(4), End: at(7)}, {Start: at(9), End: at(12)}}
	if len(UnworkedWindows(windows, nil)) != 3 {
		t.Fatal("unexpected change")
	}
	free := UnworkedWindows(windows, []Block{{Start: at(0), End: at(10)}})
	if len(free) != 1 || free[0].Start != at(10) || free[0].End != at(12) {
		t.Fatal(free)
	}
}
