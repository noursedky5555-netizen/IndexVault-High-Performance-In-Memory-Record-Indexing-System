# Testing

Tests cover insertion, duplicates, lookup, deletion, insertion after deletion, collisions, resizing, empty indexes, large datasets, and index-storage consistency.

The GUI package tests use Fyne's headless test driver to click through navigation, insertion, lookup, confirmation-based deletion, table rendering, and dashboard updates without requiring a display server.

Run:

```powershell
go test ./...
go test -race ./...
go test ./benchmarks -run '^$' -bench 'Benchmark' -benchmem -count=1
```
