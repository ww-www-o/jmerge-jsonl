package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

const usageLine = "usage: jmerge [flags] parts/*.jsonl"

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "jmerge:", err)
		os.Exit(1)
	}
}

// run parses args, merges the named shards and writes JSONL to stdout.
func run(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("jmerge", flag.ContinueOnError)
	fs.SetOutput(stderr)
	key := fs.String("key", "id", "field used to identify a record")
	ts := fs.String("ts", "updated_at", "field used to pick the newest record")
	pretty := fs.Bool("pretty", false, "indent records for inspection")
	stats := fs.Bool("stats", false, "print counters to stderr")
	fs.Usage = func() {
		fmt.Fprintln(stderr, usageLine)
		fs.PrintDefaults()
	}

	valueFlags := map[string]bool{"key": true, "ts": true}
	if err := fs.Parse(reorderArgs(args, valueFlags)); err != nil {
		return err
	}
	if *key == "" {
		return errors.New("--key must not be empty")
	}
	files := fs.Args()
	if len(files) == 0 {
		return errors.New("no input files")
	}

	readers := make([]io.Reader, 0, len(files))
	closers := make([]io.Closer, 0, len(files))
	defer func() {
		for _, c := range closers {
			_ = c.Close()
		}
	}()
	for _, name := range files {
		f, err := os.Open(name)
		if err != nil {
			return err
		}
		readers = append(readers, f)
		closers = append(closers, f)
	}

	opt := DefaultOptions()
	opt.KeyField = *key
	opt.TSField = *ts

	records, st, err := MergeStreams(readers, opt)
	if err != nil {
		return err
	}

	out := bufio.NewWriter(stdout)
	enc := json.NewEncoder(out)
	enc.SetEscapeHTML(false)
	for _, rec := range records {
		if *pretty {
			raw, err := json.MarshalIndent(rec, "", "  ")
			if err != nil {
				return err
			}
			if _, err := out.Write(append(raw, '\n')); err != nil {
				return err
			}
			continue
		}
		if err := enc.Encode(rec); err != nil {
			return err
		}
	}
	if err := out.Flush(); err != nil {
		return err
	}
	if *stats {
		fmt.Fprintf(stderr, "read=%d kept=%d replaced=%d skipped=%d\n", st.Read, st.Kept, st.Replaced, st.Skipped)
	}
	return nil
}

// reorderArgs moves flags ahead of file arguments so that
// "jmerge parts/*.jsonl --key id" parses like "--key id parts/*.jsonl".
func reorderArgs(args []string, valueFlags map[string]bool) []string {
	var flags, files []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			files = append(files, args[i+1:]...)
			break
		}
		if strings.HasPrefix(arg, "-") && arg != "-" {
			flags = append(flags, arg)
			name := strings.TrimLeft(arg, "-")
			if valueFlags[name] && !strings.Contains(arg, "=") && i+1 < len(args) {
				i++
				flags = append(flags, args[i])
			}
			continue
		}
		files = append(files, arg)
	}
	return append(flags, files...)
}
