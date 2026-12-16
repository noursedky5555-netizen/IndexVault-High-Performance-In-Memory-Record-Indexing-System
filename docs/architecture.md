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

The GUI uses `NewPersistent` to load and save versioned JSON in the user's configuration directory (`%APPDATA%\IndexVault\records.json` on Windows). Each successful insert, delete, or clear is appended and flushed to a journal, avoiding a full data rewrite for every change. On close, the GUI writes an atomic snapshot and compacts the journal. If a journal write fails, the operation is rolled back and the GUI reports the error. Startup validates the snapshot and journal, then rebuilds the hash table; record IDs are retained and runtime locations are compacted.

The Fyne window uses a persistent navigation rail and content screens. The index starts at 16 slots and doubles when the next insertion would reach or exceed 70% load. Dashboard values and the occupancy diagram refresh from service snapshots. The records table is virtualized and backed by the current record snapshot; the slot inspector reads copied slot snapshots, including stored probe distances. Benchmark comparisons use `testing.Benchmark` and report measurements collected on the running machine.

Original brand assets are maintained in `cmd/gui/assets/indexvault-logo.svg` and `cmd/gui/assets/indexvault-icon.svg`. The icon is rasterized to PNG for reliable rendering in the Fyne window, and the multi-size root `favicon.ico` is embedded as a Windows executable resource alongside product metadata.

The scaling benchmark suite builds real record/index datasets at 1K, 10K, 100K, 500K, and 1M entries. It checks every key-to-storage-location mapping before timing lookups.
