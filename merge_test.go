package main

import (
	"encoding/json"
	"io"
	"strings"
	"testing"
)

func stream(lines ...string) io.Reader {
	return strings.NewReader(strings.Join(lines, "\n") + "\n")
}

func TestMergeKeepsNewestRecord(t *testing.T) {
	old := stream(`{"id":"a","updated_at":"2024-01-02T00:00:00Z","v":1}`)
	fresh := stream(`{"id":"a","updated_at":"2024-04-02T00:00:00Z","v":2}`)

	got, stats, err := MergeStreams([]io.Reader{old, fresh}, DefaultOptions())
	if err != nil {
		t.Fatalf("merge: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("want 1 record, got %d", len(got))
	}
	if stats.Replaced != 1 {
		t.Fatalf("want 1 replacement, got %d", stats.Replaced)
	}
	if got[0]["v"].(json.Number).String() != "2" {
		t.Fatalf("want newest value, got %v", got[0]["v"])
	}
}

func TestMergeSortsKeysAndSkipsMissingKey(t *testing.T) {
	shard := stream(
		`{"id":"zeta","updated_at":"2024-01-01"}`,
		`{"id":"alpha","updated_at":"2024-01-01"}`,
		`{"updated_at":"2024-01-01"}`,
	)
	got, stats, err := MergeStreams([]io.Reader{shard}, DefaultOptions())
	if err != nil {
		t.Fatalf("merge: %v", err)
	}
	if stats.Skipped != 1 {
		t.Fatalf("want 1 skipped, got %d", stats.Skipped)
	}
	if len(got) != 2 || got[0]["id"] != "alpha" || got[1]["id"] != "zeta" {
		t.Fatalf("unexpected order: %v", got)
	}
}

func TestMergeEqualStampsKeepFirstSeen(t *testing.T) {
	first := stream(`{"id":"a","updated_at":"2024-05-05T00:00:00Z","v":"first"}`)
	second := stream(`{"id":"a","updated_at":"2024-05-05T00:00:00Z","v":"second"}`)
	got, _, err := MergeStreams([]io.Reader{first, second}, DefaultOptions())
	if err != nil {
		t.Fatalf("merge: %v", err)
	}
	if got[0]["v"] != "first" {
		t.Fatalf("want first record, got %v", got[0]["v"])
	}
}

func TestMergeRejectsMalformedLine(t *testing.T) {
	bad := stream(`{"id":"a"`, `{"id":"b"}`)
	if _, _, err := MergeStreams([]io.Reader{bad}, DefaultOptions()); err == nil {
		t.Fatal("want error for truncated line")
	}
}
