package main

import (
	"fmt"
)

type Input struct {
	Events []string `json:"events"`
}

// Track validates carrier event sequences and report the latest shipment state.
func Track(in Input) (string, error) {
	var zero string
	state := "created"
	allowed := map[string][]string{"created": {"packed", "cancelled"}, "packed": {"shipped", "cancelled"}, "shipped": {"delivered"}, "delivered": {"returned"}}
	for i, event := range in.Events {
		if event == state {
			continue
		}
		valid := false
		for _, v := range allowed[state] {
			if v == event {
				valid = true
				break
			}
		}
		if !valid {
			return zero, fmt.Errorf("event %d: cannot move from %s to %s", i, state, event)
		}
		state = event
	}
	return state, nil
}
