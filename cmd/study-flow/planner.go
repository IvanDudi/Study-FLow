package main

import (
	"time"

	"study-flow/internal/planner"
)

type task = planner.Task
type outcome = planner.Outcome
type interval = planner.Interval
type block = planner.Block

type plan struct {
	Blocks   []block
	Outcomes []outcome
	Pins     []pinStatus
}

func buildPlan(now time.Time, tasks []task, availability []interval) plan {
	result := planner.Build(now, tasks, availability)
	return plan{Blocks: result.Blocks, Outcomes: result.Outcomes}
}
