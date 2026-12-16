# IndexVault

IndexVault is a complete Go university project for the in-memory indexing of records (Chapter 10, Section 10.4, Project 64).

## Features

- Custom open-addressed hash table using FNV-1a hashing and Robin Hood collision resolution
- Dynamic resizing at 70 percent load factor
- Backward-shift deletion without permanent tombstones
- Unique-key insertion and consistent record storage
- Lookup statistics and search history
- CSV import/export
- Desktop Fyne GUI and command-line fallback
- Unit, integration, race, benchmark, and large-dataset tests

## Technology Stack

- Go
- Custom hash table
- Fyne v2
- Go testing package

## Project Structure

```text
cmd/cli/main.go
cmd/gui/main.go
internal/index/
internal/storage/
internal/record/
internal/service/
tests/integration_test.go
benchmarks/benchmark_test.go
docs/
```

## Run

```powershell
go mod tidy
go run ./cmd/cli
go run ./cmd/gui
```

The CLI accepts `insert`, `search`, `delete`, `list`, `stats`, `clear`, `export`, `import`, and `quit`.

## Test

```powershell
go test ./...
go test -race ./...
go test ./benchmarks -run '^$' -bench 'Benchmark' -benchmem -count=1
```

## Complexity

- Insert: expected and amortized average O(1); worst case O(n), resizing amortizes to O(1).
- Successful lookup: expected O(1); worst case O(n).
- Unsuccessful lookup: expected O(1); worst case O(n).
- Delete: expected O(1); backward shifting can cost O(n) for a cluster; average Robin Hood probe behavior is better.
- Resize: O(n) rehashing per resize.

## Benchmarks

The benchmark suite provides real measurements for the custom table, Go's built-in map, and linear search. Run it on the target machine rather than copying example values into documentation.

## Seven-Member Responsibility Breakdown

1. Hash table and index structure
2. Record storage
3. Insertion and duplicate prevention
4. Lookup
5. Deletion and backward shifting
6. Fyne GUI and visualization
7. Integration, tests, benchmarks, and documentation

These are assigned responsibilities for collaboration; one checkout may contain contributions made by a single account.
