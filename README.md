# jmerge-jsonl

Sharded exports usually arrive as many `.jsonl` files, and the same key
shows up in more than one shard. jmerge-jsonl folds those shards into a
single stream and keeps the record with the newest timestamp.

## What it does

- reads every shard named on the command line, one JSON object per line
- groups records by the key field (`--key`, default `id`)
- keeps the record with the newest `--ts` value (default `updated_at`)
- prints one record per key, sorted by key, to stdout
- reports counters on stderr when `--stats` is set

Timestamps are parsed as RFC 3339 first, then as `2006-01-02 15:04:05` or
`2006-01-02`; anything unparsable falls back to plain string comparison.

## Usage

```sh
go run . parts/*.jsonl --key id > merged.jsonl
```

```sh
go run . parts/one.jsonl parts/two.jsonl --key id --stats
read=1204 kept=900 replaced=214 skipped=90
```

## Edge cases

- a line without the key field is skipped and counted in `skipped`
- equal timestamps keep the record that was seen first
- empty lines are ignored; a malformed line stops the merge with an error
- number and boolean keys are compared as their text form
- flags may come before or after the file names

## Tests

```sh
go test ./...
```
