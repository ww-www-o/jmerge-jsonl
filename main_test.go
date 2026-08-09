package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeShard(t *testing.T, dir, name string, lines ...string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	body := strings.Join(lines, "\n") + "\n"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write shard: %v", err)
	}
	return path
}

func TestRunAcceptsFlagsAfterFiles(t *testing.T) {
	dir := t.TempDir()
	one := writeShard(t, dir, "one.jsonl", `{"id":"a","updated_at":"2024-01-01T00:00:00Z","v":1}`)
	two := writeShard(t, dir, "two.jsonl", `{"id":"a","updated_at":"2024-06-01T00:00:00Z","v":2}`)

	var out, errOut bytes.Buffer
	if err := run([]string{one, two, "--key", "id", "--stats"}, &out, &errOut); err != nil {
		t.Fatalf("run: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 1 {
		t.Fatalf("want 1 line, got %d", len(lines))
	}
	if !strings.Contains(lines[0], `"v":2`) {
		t.Fatalf("want newest record, got %s", lines[0])
	}
	if !strings.Contains(errOut.String(), "replaced=1") {
		t.Fatalf("want stats output, got %q", errOut.String())
	}
}

func TestRunWithoutFilesFails(t *testing.T) {
	var out, errOut bytes.Buffer
	if err := run(nil, &out, &errOut); err == nil {
		t.Fatal("want error when no files are given")
	}
}
