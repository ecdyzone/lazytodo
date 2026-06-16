package main

import "sort"

// filter.go holds the pure list transforms: deriving the filter list from the
// task set, narrowing tasks by the active filter, and sorting. Nothing here
// touches the Model or any I/O, which keeps it trivially testable.

// FilterKind distinguishes the three filter categories.
type FilterKind int

const (
	FilterAll FilterKind = iota
	FilterProject
	FilterContext
)

// FilterItem is a single selectable filter. For FilterAll, value is empty.
type FilterItem struct {
	Kind  FilterKind
	Value string // project/context name, without the +/@ prefix
}

func (f FilterItem) same(other FilterItem) bool {
	return f.Kind == other.Kind && f.Value == other.Value
}

// deriveTags returns the sorted, de-duplicated set of projects and contexts
// present across all tasks.
func deriveTags(tasks []Task) (projects, contexts []string) {
	pset := map[string]struct{}{}
	cset := map[string]struct{}{}
	for _, t := range tasks {
		for _, p := range t.Projects {
			pset[p] = struct{}{}
		}
		for _, c := range t.Contexts {
			cset[c] = struct{}{}
		}
	}
	return sortedKeys(pset), sortedKeys(cset)
}

// applyFilter returns the subset of tasks matching f. FilterAll passes
// everything through unchanged.
func applyFilter(tasks []Task, f FilterItem) []Task {
	if f.Kind == FilterAll {
		return tasks
	}
	out := make([]Task, 0, len(tasks))
	for _, t := range tasks {
		var match bool
		switch f.Kind {
		case FilterProject:
			match = contains(t.Projects, f.Value)
		case FilterContext:
			match = contains(t.Contexts, f.Value)
		}
		if match {
			out = append(out, t)
		}
	}
	return out
}

// sortTasks orders tasks for display: incomplete before complete, then by
// priority (A highest, unprioritized last). It is stable, so tasks that tie
// keep their original file order. The input is not mutated.
func sortTasks(tasks []Task) []Task {
	out := make([]Task, len(tasks))
	copy(out, tasks)
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.IsCompleted != b.IsCompleted {
			return !a.IsCompleted // incomplete first
		}
		return priorityRank(a.Priority) < priorityRank(b.Priority)
	})
	return out
}

// priorityRank maps "A".."Z" to 0..25 and "" (no priority) to a value that
// sorts last.
func priorityRank(p string) int {
	if p == "" {
		return 1 << 30
	}
	return int(p[0] - 'A')
}

// ---- small generic-ish helpers ----------------------------------------------

func sortedKeys(set map[string]struct{}) []string {
	keys := make([]string, 0, len(set))
	for k := range set {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func contains(haystack []string, needle string) bool {
	for _, h := range haystack {
		if h == needle {
			return true
		}
	}
	return false
}
