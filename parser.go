package main

import (
	"os"
	"strings"
	"time"
)

// parser.go implements a non-destructive todo.txt reader. "Non-destructive"
// means every Task retains its exact OriginalLine, so later phases can write the
// file back without losing formatting or reordering anything we didn't touch.
//
// Supported grammar (todotxt.org):
//
//	x (A) 2024-06-10 2024-06-01 Description +project @context key:value
//	│  │  │          │          └─ free text + inline tags
//	│  │  │          └─ creation date
//	│  │  └─ completion date (only on completed tasks)
//	│  └─ priority A–Z
//	└─ completion marker
//
// All leading segments are optional. Dates are YYYY-MM-DD. For incomplete tasks
// at most one leading date is consumed (creation); for completed tasks up to two
// (completion then creation).

const dateLayout = "2006-01-02"

// ParseFile reads a todo.txt file and returns the parsed tasks. A missing file
// is not an error: it yields an empty slice so the app can start on a fresh
// todo list. Blank lines are skipped but still advance the line counter, so
// LineNumber stays aligned with the on-disk file for future writebacks.
func ParseFile(path string) ([]Task, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var tasks []Task
	lines := strings.Split(string(data), "\n")
	for i, line := range lines {
		// Skip the trailing empty element produced by a final newline, and any
		// whitespace-only lines.
		if strings.TrimSpace(line) == "" {
			continue
		}
		tasks = append(tasks, ParseLine(line, i+1))
	}
	return tasks, nil
}

// ParseLine parses a single todo.txt line (1-based lineNo) into a Task. It never
// fails: anything it can't interpret as structured metadata is left in the
// Description verbatim.
func ParseLine(line string, lineNo int) Task {
	t := Task{
		OriginalLine: line,
		LineNumber:   lineNo,
		Pairs:        map[string]string{},
	}

	rest := strings.TrimSpace(line)

	// Completion marker: a lone "x" or a leading "x ".
	if rest == "x" || strings.HasPrefix(rest, "x ") {
		t.IsCompleted = true
		rest = strings.TrimSpace(strings.TrimPrefix(rest, "x"))
	}

	// Priority: exactly "(A)".."(Z)" at the start, followed by space or EOL.
	if len(rest) >= 3 && rest[0] == '(' && rest[2] == ')' &&
		rest[1] >= 'A' && rest[1] <= 'Z' &&
		(len(rest) == 3 || rest[3] == ' ') {
		t.Priority = string(rest[1])
		rest = strings.TrimSpace(rest[3:])
	}

	fields := strings.Fields(rest)

	// Leading dates. Completed tasks may carry two (completion, creation);
	// incomplete tasks at most one (creation).
	maxDates := 1
	if t.IsCompleted {
		maxDates = 2
	}
	var dates []time.Time
	consumed := 0
	for consumed < len(fields) && consumed < maxDates {
		d, ok := parseDate(fields[consumed])
		if !ok {
			break
		}
		dates = append(dates, d)
		consumed++
	}
	switch {
	case t.IsCompleted && len(dates) == 2:
		t.CompletionDate, t.CreationDate = dates[0], dates[1]
	case t.IsCompleted && len(dates) == 1:
		t.CompletionDate = dates[0]
	case !t.IsCompleted && len(dates) == 1:
		t.CreationDate = dates[0]
	}

	descFields := fields[consumed:]
	t.Description = strings.Join(descFields, " ")

	// Inline tags. Projects (+x), contexts (@x), and key:value pairs are
	// extracted but left in the Description, which is how todo.txt treats them.
	for _, f := range descFields {
		switch {
		case len(f) > 1 && f[0] == '+':
			t.Projects = append(t.Projects, f[1:])
		case len(f) > 1 && f[0] == '@':
			t.Contexts = append(t.Contexts, f[1:])
		default:
			if k, v, ok := splitPair(f); ok {
				t.Pairs[k] = v
			}
		}
	}

	// Some tools encode the priority of a completed task as pri:A; honor it if
	// no explicit "(A)" was present.
	if t.Priority == "" {
		if v, ok := t.Pairs["pri"]; ok && len(v) == 1 && v[0] >= 'A' && v[0] <= 'Z' {
			t.Priority = v
		}
	}

	return t
}

// parseDate accepts a strict YYYY-MM-DD token.
func parseDate(s string) (time.Time, bool) {
	d, err := time.Parse(dateLayout, s)
	if err != nil {
		return time.Time{}, false
	}
	return d, true
}

// splitPair recognizes a key:value token (both sides non-empty, no leading
// +/@). It deliberately ignores tokens like "http://x" by requiring the key to
// be free of slashes.
func splitPair(f string) (key, value string, ok bool) {
	i := strings.IndexByte(f, ':')
	if i <= 0 || i == len(f)-1 {
		return "", "", false
	}
	key, value = f[:i], f[i+1:]
	if strings.ContainsAny(key, "/+@ ") {
		return "", "", false
	}
	return key, value, true
}

// ---- today.txt --------------------------------------------------------------

// ParseTodayFile reads the ephemeral daily schedule file. Like ParseFile, a
// missing file is not an error. Lines that don't parse as a time block are
// skipped (the file is meant to be hand-editable, so we tolerate noise).
func ParseTodayFile(path string) ([]ScheduleBlock, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var blocks []ScheduleBlock
	for _, line := range strings.Split(string(data), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		if b, ok := ParseScheduleLine(line); ok {
			blocks = append(blocks, b)
		}
	}
	return blocks, nil
}

// ParseScheduleLine parses one "HH:MM-HH:MM Description" line. Start/end times
// are validated and normalized to "HH:MM"; the remainder is the description.
func ParseScheduleLine(line string) (ScheduleBlock, bool) {
	fields := strings.SplitN(strings.TrimSpace(line), " ", 2)
	rangePart := fields[0]

	se := strings.SplitN(rangePart, "-", 2)
	if len(se) != 2 {
		return ScheduleBlock{}, false
	}
	startMin, ok1 := parseClock(se[0])
	endMin, ok2 := parseClock(se[1])
	if !ok1 || !ok2 {
		return ScheduleBlock{}, false
	}

	desc := ""
	if len(fields) == 2 {
		desc = strings.TrimSpace(fields[1])
	}
	return ScheduleBlock{
		StartTime:   formatClock(startMin),
		EndTime:     formatClock(endMin),
		Description: desc,
	}, true
}
