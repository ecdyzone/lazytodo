package main

import (
	"os"
	"path/filepath"
	"strings"
)

// persist.go owns writing todo.txt back to disk. Two invariants drive it:
//
//  1. Non-destructive: a task we never modified is written out byte-for-byte as
//     it was read (its OriginalLine). Only tasks flagged dirty are re-rendered
//     from their fields.
//  2. Atomic: we write to a temp file in the same directory and os.Rename it
//     over the target, so a crash mid-write can never truncate the real file.

// SerializeTasks renders the full file content (with a trailing newline) in the
// tasks' current order. Untouched tasks keep their exact original line.
func SerializeTasks(tasks []Task) string {
	if len(tasks) == 0 {
		return ""
	}
	lines := make([]string, len(tasks))
	for i, t := range tasks {
		lines[i] = serializeTask(t)
	}
	return strings.Join(lines, "\n") + "\n"
}

// serializeTask renders one task to a todo.txt line. Clean (non-dirty) tasks are
// returned verbatim; dirty tasks are rebuilt from their structured fields.
//
// Rebuilt layout:
//
//	completed:   x [completionDate] [creationDate] description
//	incomplete:  [(P)] [creationDate] description
//
// Priority is intentionally omitted from completed lines (per the common
// todo.txt convention). It is retained in the in-memory Task, so toggling a task
// back to open within the same session restores its priority.
func serializeTask(t Task) string {
	if !t.dirty {
		return t.OriginalLine
	}

	var toks []string
	if t.IsCompleted {
		toks = append(toks, "x")
		if !t.CompletionDate.IsZero() {
			toks = append(toks, t.CompletionDate.Format(dateLayout))
			if !t.CreationDate.IsZero() {
				toks = append(toks, t.CreationDate.Format(dateLayout))
			}
		}
	} else {
		if t.Priority != "" {
			toks = append(toks, "("+t.Priority+")")
		}
		if !t.CreationDate.IsZero() {
			toks = append(toks, t.CreationDate.Format(dateLayout))
		}
	}
	if t.Description != "" {
		toks = append(toks, t.Description)
	}
	return strings.Join(toks, " ")
}

// SerializeSchedule renders the daily schedule, one "HH:MM-HH:MM Description"
// line per block, in chronological order.
func SerializeSchedule(blocks []ScheduleBlock) string {
	if len(blocks) == 0 {
		return ""
	}
	sorted := sortSchedule(blocks)
	lines := make([]string, len(sorted))
	for i, b := range sorted {
		if b.Description == "" {
			lines[i] = b.StartTime + "-" + b.EndTime
		} else {
			lines[i] = b.StartTime + "-" + b.EndTime + " " + b.Description
		}
	}
	return strings.Join(lines, "\n") + "\n"
}

// WriteTodo atomically writes the master todo.txt content.
func WriteTodo(path, content string) error { return atomicWrite(path, content) }

// WriteToday atomically writes the ephemeral today.txt content. It is a separate
// entry point to make the dual-file design explicit at call sites, but shares
// the same atomic-write core.
func WriteToday(path, content string) error { return atomicWrite(path, content) }

// atomicWrite writes content to path via a temp file in the same directory
// followed by os.Rename, so an interrupted write can never corrupt the target.
// Existing file permissions are preserved.
func atomicWrite(path, content string) error {
	dir := filepath.Dir(path)
	if dir == "" {
		dir = "."
	}

	tmp, err := os.CreateTemp(dir, ".lazytodo-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName) // best-effort cleanup if anything below fails

	if _, err := tmp.WriteString(content); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}

	if info, statErr := os.Stat(path); statErr == nil {
		_ = os.Chmod(tmpName, info.Mode())
	}

	return os.Rename(tmpName, path)
}
