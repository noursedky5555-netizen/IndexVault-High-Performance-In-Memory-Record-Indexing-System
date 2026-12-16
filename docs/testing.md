# Testing

Tests cover insertion, duplicates, lookup, deletion, insertion after deletion, collisions, resizing, empty indexes, large datasets, and index-storage consistency.

Run:

```powershell
go test ./...
go test -race ./...
go test ./benchmarks -run '^$' -bench 'Benchmark' -benchmem -count=1
```
