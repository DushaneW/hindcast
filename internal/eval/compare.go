package eval

import (
	"fmt"
	"sort"
	"strings"
)

type Change struct {
	Scenario string `json:"scenario"`
	Before   string `json:"before"`
	After    string `json:"after"`
}

func outcome(r Result) string {
	if r.Error != "" {
		return "error"
	}
	if r.Pass {
		return "pass"
	}
	return "fail"
}

func indexResults(rows []Result) (map[string]Result, error) {
	if len(rows) == 0 {
		return nil, fmt.Errorf("empty results")
	}
	m := make(map[string]Result, len(rows))
	for _, r := range rows {
		if _, exists := m[r.Scenario]; exists || strings.TrimSpace(r.Scenario) == "" {
			return nil, fmt.Errorf("empty or duplicate scenario %q", r.Scenario)
		}
		m[r.Scenario] = r
	}
	return m, nil
}

// Compare joins two eval exports by scenario name in stable order.
func Compare(before, after []Result) ([]Change, error) {
	a, err := indexResults(before)
	if err != nil {
		return nil, fmt.Errorf("baseline: %w", err)
	}
	b, err := indexResults(after)
	if err != nil {
		return nil, fmt.Errorf("candidate: %w", err)
	}
	var changes []Change
	for name, old := range a {
		change := Change{Scenario: name, Before: outcome(old), After: "missing"}
		if next, ok := b[name]; ok {
			change.After = outcome(next)
		}
		changes = append(changes, change)
	}
	for name, next := range b {
		if _, ok := a[name]; !ok {
			changes = append(changes, Change{Scenario: name, Before: "missing", After: outcome(next)})
		}
	}
	sort.Slice(changes, func(i, j int) bool { return changes[i].Scenario < changes[j].Scenario })
	return changes, nil
}

// Regression includes lost coverage and new execution errors.
func (c Change) Regression() bool {
	return c.After == "missing" || (c.Before == "pass" && c.After != "pass") || (c.After == "error" && c.Before != "error" && c.Before != "missing")
}
