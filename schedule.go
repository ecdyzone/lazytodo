package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// schedule.go holds the pure time logic for the daily scheduler: parsing and
// formatting HH:MM clock values, interpreting the "duration or end" field, and
// ordering blocks chronologically. No Model or I/O here.

// parseClock parses a clock value into minutes-since-midnight. It accepts
// "HH:MM", "H:MM", and a bare hour ("8" -> 08:00).
func parseClock(s string) (int, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false
	}

	var h, m int
	if strings.Contains(s, ":") {
		parts := strings.SplitN(s, ":", 2)
		hh, err1 := strconv.Atoi(strings.TrimSpace(parts[0]))
		mm, err2 := strconv.Atoi(strings.TrimSpace(parts[1]))
		if err1 != nil || err2 != nil {
			return 0, false
		}
		h, m = hh, mm
	} else {
		hh, err := strconv.Atoi(s)
		if err != nil {
			return 0, false
		}
		h, m = hh, 0
	}

	if h < 0 || h > 23 || m < 0 || m > 59 {
		return 0, false
	}
	return h*60 + m, true
}

// formatClock renders minutes-since-midnight as "HH:MM", clamped to a valid day.
func formatClock(min int) string {
	if min < 0 {
		min = 0
	}
	if min > 23*60+59 {
		min = 23*60 + 59
	}
	return fmt.Sprintf("%02d:%02d", min/60, min%60)
}

// parseDuration parses a duration like "1h", "30m", "90m", or "1h30m" into
// minutes. A bare number (no h/m unit) is rejected so it can fall through to
// clock parsing instead.
func parseDuration(s string) (int, bool) {
	s = strings.TrimSpace(strings.ToLower(s))
	if s == "" {
		return 0, false
	}

	total, num := 0, ""
	matched := false
	for _, r := range s {
		switch {
		case r >= '0' && r <= '9':
			num += string(r)
		case r == 'h':
			if num == "" {
				return 0, false
			}
			n, _ := strconv.Atoi(num)
			total += n * 60
			num, matched = "", true
		case r == 'm':
			if num == "" {
				return 0, false
			}
			n, _ := strconv.Atoi(num)
			total += n
			num, matched = "", true
		default:
			return 0, false
		}
	}
	if num != "" || !matched {
		return 0, false // trailing number without a unit, or no unit at all
	}
	return total, true
}

// resolveEnd interprets the second scheduling field, which may be either an
// explicit end clock ("09:00") or a duration from the start ("1h", "90m"). It
// returns the resulting end time in minutes and requires end > start.
func resolveEnd(startMin int, s string) (int, bool) {
	s = strings.TrimSpace(s)

	// Duration form first (only matches when an h/m unit is present).
	if d, ok := parseDuration(s); ok {
		end := startMin + d
		if end <= startMin {
			return 0, false
		}
		return end, true
	}

	// Otherwise treat it as an explicit end clock.
	if e, ok := parseClock(s); ok && e > startMin {
		return e, true
	}
	return 0, false
}

// sortSchedule returns a chronologically ordered copy of blocks (by start time,
// then end time). The input is not mutated.
func sortSchedule(blocks []ScheduleBlock) []ScheduleBlock {
	out := make([]ScheduleBlock, len(blocks))
	copy(out, blocks)
	sort.SliceStable(out, func(i, j int) bool {
		si, _ := parseClock(out[i].StartTime)
		sj, _ := parseClock(out[j].StartTime)
		if si != sj {
			return si < sj
		}
		ei, _ := parseClock(out[i].EndTime)
		ej, _ := parseClock(out[j].EndTime)
		return ei < ej
	})
	return out
}
