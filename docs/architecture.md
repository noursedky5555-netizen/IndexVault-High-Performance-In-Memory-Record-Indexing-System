# Architecture

![IndexVault logo](../cmd/gui/assets/indexvault-logo.svg)

The application uses a layered design:

- `internal/record` defines the record model.
- `internal/storage` owns record locations and active/deleted state.
- `internal/index` implements hashing, Robin Hood insertion, lookup, resizing, and backward-shift deletion.
- `internal/service` coordinates storage and indexing and exposes CLI/GUI operations.
- `cmd/cli` provides an interactive fallback.
- `cmd/gui` provides the Fyne desktop interface.

All data modifications pass through `IndexService`, keeping GUI and CLI behavior consistent with the core implementation. The desktop window is the primary interface; the terminal client is a fallback.

The Fyne window uses a persistent navigation rail and content screens. Dashboard values and the occupancy diagram refresh from service snapshots. The records table is virtualized and backed by the current record snapshot; the slot inspector reads copied slot snapshots, including stored probe distances. Benchmark comparisons use `testing.Benchmark` and report measurements collected on the running machine.

Original brand assets are maintained in `cmd/gui/assets/indexvault-logo.svg` and `cmd/gui/assets/indexvault-icon.svg`, embedded in the Go application at build time.
