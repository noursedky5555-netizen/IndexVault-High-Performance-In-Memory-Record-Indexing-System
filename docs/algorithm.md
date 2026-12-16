# Algorithms

## Hashing

The implementation uses FNV-1a over the UTF-8 key bytes. The 64-bit hash is reduced with modulo the table capacity to select a home slot.

## Robin Hood Hashing

Each occupied slot stores its probe distance from the home position. An inserted entry is placed at the first empty slot or displaces an entry whose probe distance is lower than the incoming entry. This shares long probe chains and reduces lookup variance.

## Resizing

The table rehashes when load factor reaches 70 percent, doubling the capacity and reinserting every occupied entry.

## Deletion

Deletion finds the key and clears the slot, then shifts subsequent entries backward while their home position is not the cleared slot. This avoids permanent tombstones while preserving cluster lookup correctness.
