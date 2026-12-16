![IndexVault logo](cmd/gui/assets/indexvault-logo.svg)

# IndexVault

IndexVault is a Go desktop application for in-memory record indexing (Chapter 10, Section 10.4, Project 64). The Fyne desktop GUI is the primary interface; the CLI remains an optional fallback.

## Features

- Original navy-and-blue IndexVault wordmark and application icon
- Custom Robin Hood open-addressed hash table using FNV-1a hashing
- Unique-key insertion, indexed lookup, and backward-shift deletion
- Delete-all action with a confirmation dialog and PIN `1234`
- 16 initial hash slots, with automatic resizing as the next insertion reaches the 70% load threshold
- Separate record IDs, storage locations, and hash-table slots
- Automatic JSON persistence in the current user's configuration folder
- Live dashboard, record table, and slot-by-slot index visualization
- CSV import and export through native file dialogs
- Runtime lookup comparison against Go map and linear search
- CLI fallback, unit and UI interaction tests, race tests, and Go benchmarks

## Desktop application

```powershell
go run ./cmd/gui
```

The window contains Dashboard, Insert Record, Search Record, Delete Record, Records, Index Visualization, Benchmarks, and About screens. Insert, lookup, deletion, CSV operations, visualization, and measured benchmarks call the Go implementation directly.
Keys are text and are not changed into record IDs. The app assigns IDs separately; storage locations and hash-table slots are separate positions. The Records and Index Visualization screens label these values separately.
Records are journaled after successful changes and restored when the GUI starts. On Windows, the snapshot and journal are `%APPDATA%\IndexVault\records.json` and `%APPDATA%\IndexVault\records.json.journal`; closing the app writes a compact snapshot. Saved data includes record IDs while slot locations are rebuilt when reopened.
Press Enter in the key or name fields to submit inserts, and in the search/delete key fields to run those actions. Pressing Enter in the additional-information field adds a line; Shift+Enter submits the record.

## Windows executable

The project includes the original SVG wordmark and a high-contrast multi-size `favicon.ico` icon. The icon and product details are embedded in the built executable.

```powershell
New-Item -ItemType Directory -Force dist | Out-Null
go build -o .\dist\IndexVault.exe .\cmd\gui
```

The Fyne Windows desktop driver requires a 64-bit C compiler. See the MinGW-w64 setup below if `go build` reports a CGO compiler error. The ready-to-run executable is in `dist\IndexVault.exe`.

Fyne uses native GLFW/OpenGL bindings on Windows. The application source and all core logic are Go; building its native desktop driver requires a working 64-bit C compiler for the bindings. With Scoop's MinGW-w64 installed, for example:

```powershell
$prefix = scoop prefix mingw-winlibs
$env:PATH = "$prefix\bin;" + $env:PATH
$env:CC = "$prefix\bin\gcc.exe"
$env:CXX = "$prefix\bin\g++.exe"
go run ./cmd/gui
```

## CLI fallback

```powershell
go run ./cmd/cli
```

Commands: `insert`, `search`, `delete`, `list`, `stats`, `clear`, `export`, `import`, and `quit`.

## Build and test

```powershell
go build ./...
go test ./...
go test -race ./...
go test ./benchmarks -run '^$' -bench 'Benchmark' -benchmem -count=1
go test ./benchmarks -run '^$' -bench '^BenchmarkRobinHoodLookupByRecordCount$' -benchmem -count=1
```

The GUI's widget interactions are also covered using Fyne's test driver (`go test -tags ci ./cmd/gui`).
The scaling benchmark builds and checks 1K, 10K, 100K, 500K, and 1M records before measuring custom-index lookups.

## Algorithms and complexity

- **Insert:** expected O(1); worst case O(n). Resizing is O(n) and amortized across inserts.
- **Lookup:** expected O(1); worst case O(n).
- **Delete:** expected O(1); backward shifting is O(cluster length), worst case O(n).
- **Resize:** O(n) to rehash occupied slots.

The Robin Hood rule places the farther-probed entry first and moves the displaced entry forward. Find can stop when it reaches an empty slot or a slot whose probe distance is smaller than the search distance. Backward-shift deletion repairs the probe cluster without tombstones.

The Benchmarks screen builds matching datasets and runs calibrated Go measurements for the custom index, Go's built-in map, and linear search. Results are measured on the current machine and are not hardcoded. `go test ./benchmarks -bench ...` provides a separate reproducible test-benchmark suite.

## Project structure

```text
cmd/
  cli/                 Optional terminal fallback
  gui/                 Fyne desktop app, screens, theme, and original SVG assets
internal/
  benchmark/           Runtime lookup measurements
  index/               Hashing, Robin Hood table, resize, and deletion
  record/              Record data type
  service/              Shared business operations and CSV support
  storage/              Record locations and storage
tests/                  Core integration tests
benchmarks/              Go testing benchmarks
docs/                    Architecture, algorithms, testing, and IEEE summary
```

## Seven-member responsibility breakdown

1. Hash table and index structure
2. Record storage
3. Insertion and duplicate prevention
4. Lookup
5. Deletion and backward shifting
6. Desktop GUI and user experience
7. Integration, tests, benchmarks, and documentation

These are collaboration roles, not a claim that seven accounts contributed to this checkout.
