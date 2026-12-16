# Algorithms

## Hashing

The implementation uses FNV-1a over the UTF-8 key bytes. The 64-bit hash is reduced with modulo the table capacity to select a home slot.

## Robin Hood Hashing

Each occupied slot stores its probe distance from the home position. An inserted entry is placed at the first empty slot or displaces an entry whose probe distance is lower than the incoming entry. This shares long probe chains and reduces lookup variance.

Insertion first checks for an existing key before mutating any slot. After displacement, the entry that continues probing is advanced from the slot where it was displaced. Lookup may stop early when the resident probe distance is smaller than the query's current distance.

## Resizing

Before insertion, the table rehashes and doubles when the next entry would reach or exceed the 70 percent load threshold. Existing keys and record locations are reinserted into the new table.

## Deletion

Deletion finds the key and clears the slot, then shifts subsequent entries backward while their home position is not the cleared slot. This avoids permanent tombstones while preserving cluster lookup correctness.
