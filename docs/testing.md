# Testing

Tests cover insertion, duplicates, lookup, deletion, insertion after deletion, collisions, resizing, empty indexes, large datasets, and index-storage consistency.

Persistence tests cover restart/reload, preserved record IDs, atomic replacement of existing files, corrupt-file rejection, and in-memory rollback when saving fails.

The GUI package tests use Fyne's headless test driver to click through navigation, insertion, lookup, confirmation-based deletion, PIN-protected delete-all, table rendering, and dashboard updates without requiring a display server. The delete-all test checks that a wrong PIN preserves the records and the correct PIN resets records, IDs, lookup counts, and index capacity.

Run:

```powershell
go test ./...
go test -race ./...
go test ./benchmarks -run '^$' -bench 'Benchmark' -benchmem -count=1
go test ./benchmarks -run '^$' -bench '^BenchmarkRobinHoodLookupByRecordCount$' -benchmem -count=1
```

The scaling benchmark verifies every key-to-storage-location mapping at 1K, 10K, 100K, 500K, and 1M records before timing lookups.
