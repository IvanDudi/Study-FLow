package main

import (
	"slices"
	"time"

	"study-flow/internal/planner"
)

type task struct {
	ID        int
	Title     string
	Deadline  time.Time
	Remaining int
	Category  string
}

type interval = planner.Interval
type block = planner.Block

type outcome struct {
	task
	Planned, Missing int
	Overdue          bool
}

type plan struct {
	Blocks   []block
	Outcomes []outcome
	Pins     []pinStatus
}

func buildPlan(now time.Time, tasks []task, availability []interval) plan {
	free := planner.MergeWindows(availability)
	first := 0
	for first < len(free) && !free[first].End.After(now) {
		first++
	}
	if first < len(free) && free[first].Start.Before(now) {
		free[first].Start = now
	}

	ordered := slices.Clone(tasks)
	slices.SortStableFunc(ordered, func(a, b task) int { return a.Deadline.Compare(b.Deadline) })
	var result plan
	for _, t := range ordered {
		row := outcome{task: t, Missing: t.Remaining, Overdue: t.Remaining > 0 && !t.Deadline.After(now)}
		for first < len(free) && row.Missing > 0 && free[first].Start.Before(t.Deadline) {
			window := &free[first]
			available := window.End.Sub(window.Start)
			if available < time.Minute {
				first++
				continue
			}
			beforeDeadline := min(available, t.Deadline.Sub(window.Start))
			minutes := min(row.Missing, int(beforeDeadline/time.Minute))
			if minutes == 0 {
				// Leave the window intact for tasks with later deadlines.
				break
			}
			end := window.Start.Add(time.Duration(minutes) * time.Minute)
			result.Blocks = append(result.Blocks, block{Title: t.Title, TaskID: t.ID, Start: window.Start, End: end})
			row.Missing -= minutes
			window.Start = end
		}
		row.Planned = t.Remaining - row.Missing
		result.Outcomes = append(result.Outcomes, row)
	}
	return result
}
