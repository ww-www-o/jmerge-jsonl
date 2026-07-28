package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"
)

// Options controls how MergeStreams picks the winning record for each key.
type Options struct {
	KeyField string
	TSField  string
	Layouts  []string
}

// DefaultOptions returns the merge defaults used by the CLI.
func DefaultOptions() Options {
	return Options{
		KeyField: "id",
		TSField:  "updated_at",
		Layouts:  []string{time.RFC3339Nano, time.RFC3339, "2006-01-02 15:04:05", "2006-01-02"},
	}
}

// Stats summarises a merge run.
type Stats struct {
	Read     int
	Kept     int
	Replaced int
	Skipped  int
}

// MergeStreams merges JSONL readers into one record per key, sorted by key.
func MergeStreams(readers []io.Reader, opt Options) ([]map[string]any, Stats, error) {
	var stats Stats
	best := make(map[string]map[string]any)
	stamp := make(map[string]string)

	for _, r := range readers {
		scanner := bufio.NewScanner(r)
		scanner.Buffer(make([]byte, 0, 64*1024), 8*1024*1024)
		line := 0
		for scanner.Scan() {
			line++
			text := strings.TrimSpace(scanner.Text())
			if text == "" {
				continue
			}
			stats.Read++
			rec, err := decodeRecord(text)
			if err != nil {
				return nil, stats, fmt.Errorf("line %d: %w", line, err)
			}
			key, ok := lookupKey(rec, opt.KeyField)
			if !ok {
				stats.Skipped++
				continue
			}
			ts := lookupString(rec, opt.TSField)
			prevStamp, seen := stamp[key]
			if !seen {
				best[key] = rec
				stamp[key] = ts
				continue
			}
			if newerStamp(ts, prevStamp, opt.Layouts) {
				best[key] = rec
				stamp[key] = ts
				stats.Replaced++
			}
		}
		if err := scanner.Err(); err != nil {
			return nil, stats, err
		}
	}

	keys := make([]string, 0, len(best))
	for k := range best {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	out := make([]map[string]any, 0, len(keys))
	for _, k := range keys {
		out = append(out, best[k])
	}
	stats.Kept = len(out)
	return out, stats, nil
}

func decodeRecord(text string) (map[string]any, error) {
	dec := json.NewDecoder(strings.NewReader(text))
	dec.UseNumber()
	var rec map[string]any
	if err := dec.Decode(&rec); err != nil {
		return nil, err
	}
	if rec == nil {
		return nil, errors.New("record is not a JSON object")
	}
	return rec, nil
}

func lookupKey(rec map[string]any, field string) (string, bool) {
	v, ok := rec[field]
	if !ok || v == nil {
		return "", false
	}
	switch t := v.(type) {
	case string:
		if t == "" {
			return "", false
		}
		return t, true
	case json.Number:
		return t.String(), true
	case bool:
		return fmt.Sprintf("%t", t), true
	default:
		raw, err := json.Marshal(t)
		if err != nil {
			return "", false
		}
		return string(raw), true
	}
}

func lookupString(rec map[string]any, field string) string {
	v, ok := rec[field]
	if !ok || v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprintf("%v", v)
}

func newerStamp(candidate, current string, layouts []string) bool {
	if candidate == "" {
		return false
	}
	if current == "" {
		return true
	}
	a, okA := parseStamp(candidate, layouts)
	b, okB := parseStamp(current, layouts)
	if okA && okB {
		if a.Equal(b) {
			return false
		}
		return a.After(b)
	}
	return candidate > current
}

func parseStamp(value string, layouts []string) (time.Time, bool) {
	for _, layout := range layouts {
		if t, err := time.Parse(layout, value); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}
