//go:build js && wasm

// Study Flow's browser entry point reads only the inputs for a single calculation.
package main

import (
	"encoding/json"
	"syscall/js"
	"time"

	"study-flow/internal/planner"
)

type request struct {
	Now     time.Time
	Tasks   []planner.Task
	Windows []planner.Interval
}

func calculate(_ js.Value, args []js.Value) any {
	var input request
	if len(args) != 1 || json.Unmarshal([]byte(args[0].String()), &input) != nil {
		return nil
	}
	plan := planner.Build(input.Now, input.Tasks, input.Windows)
	data, err := json.Marshal(plan)
	if err != nil {
		return nil
	}
	return string(data)
}

func main() {
	js.Global().Set("studyFlowPlan", js.FuncOf(calculate))
	select {}
}
