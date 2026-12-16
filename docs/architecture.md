# Architecture

The application uses a layered design:

- `internal/record` defines the record model.
- `internal/storage` owns record locations and active/deleted state.
- `internal/index` implements hashing, Robin Hood insertion, lookup, resizing, and backward-shift deletion.
- `internal/service` coordinates storage and indexing and exposes CLI/GUI operations.
- `cmd/cli` provides an interactive fallback.
- `cmd/gui` provides the Fyne desktop interface.

All data modifications pass through `IndexService`, keeping GUI and CLI behavior consistent with the core implementation.
