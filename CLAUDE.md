# Advent of Code 2026 (Go)

Go module `aoc2026` (Go 1.27). One standalone `package main` per day. See
[README.md](README.md) for the full workflow; this file is the quick reference.

## Layout

```text
dayNN/
  main.go        solution: part1(input []int) / part2(...)  (signatures vary per day)
  main_test.go   tests + benchmarks against the example input
  test.txt       example input from the puzzle text
  input.txt      personal puzzle input (git-ignored)
aoc/             shared helpers, package "aoc" (import "aoc2026/aoc")
_template/       main.go + main_test.go copied into each new day
new-day.sh       ./new-day.sh N  -> scaffolds dayNN/ from _template/
```

## Commands

From a day folder (`cd dayNN`):

```bash
go test                     # run tests (-v for detail, -run Part1 to filter)
go run . test.txt           # build + run against the example
go run .                    # run against input.txt (the default)
go test -bench . -run '^$'  # benchmark part1/part2 on input.txt (-benchmem for allocs)
```

From the repo root:

```bash
go test ./...   # every day's tests
go vet ./...    # vet everything
gofmt -l .      # list files needing formatting (should print nothing)
```

## Conventions

- Keep `gofmt` and `go vet` clean; `gofmt -l .` should print nothing.
- camelCase names; exported (shared) helpers in `aoc/` need an Uppercase name + a test.
- Wrap errors with `fmt.Errorf("...: %w", err)`; helpers return errors, `main` does the `os.Exit`.
- Parse the input once (e.g. `parseInts`) and pass the parsed data into `part1`/`part2`,
  so benchmarks time only the solving.

## Shared helpers (`aoc/`)

Reusable, puzzle-agnostic helpers live in the `aoc` package. To add one: write it in
`aoc/` with an Uppercase name, add a test in `aoc/aoc_test.go`, and list it in the README.
Current: `aoc.Mod(a, m)` — non-negative modulo (like Rust's `rem_euclid`).
