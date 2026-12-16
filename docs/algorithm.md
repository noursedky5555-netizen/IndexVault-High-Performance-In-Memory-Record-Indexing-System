# Algorithms

## Keys and positions

A key is text. It is not replaced by its hash or by the record ID. The app trims leading and trailing spaces, then uses the key text to calculate a starting hash-table slot.

Each record also has an automatically assigned ID and a storage location. The hash-table slot is a third, separate position. The GUI labels these separately so the key, ID, and locations are easy to tell apart.

## Hashing

The implementation uses FNV-1a over the UTF-8 key bytes. It reduces the 64-bit hash modulo the table capacity to select the key's first slot. This slot is not the record's storage location.

## Robin Hood Hashing

Each occupied slot stores its probe distance from the home position. An inserted entry is placed at the first empty slot or displaces an entry whose probe distance is lower than the incoming entry. This shares long probe chains and reduces lookup variance.

Insertion first checks for an existing key before mutating any slot. After displacement, the entry that continues probing is advanced from the slot where it was displaced. Lookup may stop early when the resident probe distance is smaller than the query's current distance.

## Resizing

Before insertion, the table rehashes and doubles when the next entry would reach or exceed the 70 percent load threshold. Existing keys and record locations are reinserted into the new table.

## Deletion

Deletion finds the key and clears the slot, then shifts subsequent entries backward while their home position is not the cleared slot. This avoids permanent tombstones while preserving cluster lookup correctness.
