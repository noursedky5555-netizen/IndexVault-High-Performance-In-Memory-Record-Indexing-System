# How IndexVault works

![IndexVault logo](../cmd/gui/assets/indexvault-logo.svg)

IndexVault stores records and uses its own hash table to find them quickly. The GUI and optional CLI both call the same service, so they use the same insert, search, and delete code.

## Four values that are easy to mix up

- **Key**: text entered by the user. It is not converted into a number. Leading and trailing spaces are trimmed; spaces inside the key are kept.
- **Record ID**: a number assigned by the app when a record is added. IDs continue after saved records and are not reset when a record is deleted.
- **Storage location**: where the record is kept in the storage list.
- **Table slot**: where the key is currently placed in the hash table. The hash calculation and collisions determine this slot.

These values are different. In a new, empty app, inserting the key `key = 1` gives it Record ID `1` and storage location `0`. The table slot is calculated separately. Inserting the key `1` next keeps the key as `1`, gives it Record ID `2`, and storage location `1`.

If the app already has records, a new record can receive an ID such as `32`. That means it is the next record ID; it does not mean the key changed to `32`. The Records screen shows the key, ID, and storage location. Index Visualization shows table slots.

## What happens during each operation

1. **Insert:** The service trims the outside of the key and checks that it is not empty or already in use. It stores the record, then adds the key and storage location to the hash table.
2. **Search:** The table hashes the exact key text to find its starting slot. It checks nearby slots if there is a collision, then uses the saved location to retrieve the record.
3. **Delete:** The table removes the key and shifts nearby entries back so searches still work. The record is removed from storage too.
4. **Fresh start:** The Records screen has a delete-all button. It asks for confirmation and PIN `1234`, then clears records and lookup counts and resets IDs and table capacity. This fixed PIN is only an extra mistake-prevention step, not real account security.

The table starts with 16 slots. When an insertion would make it 70% full, it doubles in size and moves the existing keys into the new table. This keeps the table from getting too crowded.

## Robin Hood Hashing in brief

The hash function picks a key's first slot. If that slot is occupied, the table checks the next one. It counts how many slots each key has moved from its first choice. When a new key has moved farther than the key in its way, it takes that slot and the other key continues searching. This shares long searches across keys.

When a key is deleted, later keys in that search group move back one slot at a time until the next key is already in its first-choice slot. No deleted-slot markers are needed.

## Project folders

- `internal/record`: the fields stored for each record.
- `internal/storage`: keeps records and assigns their IDs and storage locations.
- `internal/index`: hashes keys and implements the custom hash table.
- `internal/service`: connects storage and the index; used by both interfaces.
- `cmd/gui`: the Fyne desktop application.
- `cmd/cli`: the optional terminal interface.

## Saving data

The GUI loads records from the user's configuration folder. Each successful change is written to a journal so it can be recovered after a restart. When the app closes, it writes a compact JSON snapshot. On startup, the index is rebuilt from the saved keys and their records.
