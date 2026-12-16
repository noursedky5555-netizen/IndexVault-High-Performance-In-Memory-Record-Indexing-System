package index

import "errors"

var (
	ErrDuplicate = errors.New("duplicate key")
	ErrNotFound  = errors.New("key not found")
)

type Slot struct {
	Occupied      bool
	Key           string
	Location      int
	Hash          uint64
	ProbeDistance int
}

type HashTable struct {
	slots   []Slot
	count   int
	maxLoad float64
}

func NewHashTable(initialCapacity int) *HashTable {
	if initialCapacity < 8 {
		initialCapacity = 8
	}
	return &HashTable{slots: make([]Slot, initialCapacity), maxLoad: 0.70}
}

func (t *HashTable) Capacity() int { return len(t.slots) }
func (t *HashTable) Count() int    { return t.count }
func (t *HashTable) LoadFactor() float64 {
	if len(t.slots) == 0 {
		return 0
	}
	return float64(t.count) / float64(len(t.slots))
}

func (t *HashTable) Insert(key string, location int) error {
	if _, found := t.Find(key); found {
		return ErrDuplicate
	}
	if float64(t.count+1)/float64(len(t.slots)) >= t.maxLoad {
		if err := t.resize(len(t.slots) * 2); err != nil {
			return err
		}
	}
	hash := Hash(key)
	entry := Slot{Occupied: true, Key: key, Location: location, Hash: hash}
	pos := int(hash % uint64(len(t.slots)))

	for i := 0; i < len(t.slots); i++ {
		entry.ProbeDistance = ProbeDistance(entry.Hash, pos, len(t.slots))
		if !t.slots[pos].Occupied {
			t.slots[pos] = entry
			t.count++
			return nil
		}
		currentDistance := ProbeDistance(t.slots[pos].Hash, pos, len(t.slots))
		if entry.ProbeDistance > currentDistance {
			entry, t.slots[pos] = t.slots[pos], entry
		}
		pos = (pos + 1) % len(t.slots)
	}
	return ErrDuplicate
}

func (t *HashTable) Find(key string) (int, bool) {
	home := int(Hash(key) % uint64(len(t.slots)))
	for i := 0; i < len(t.slots); i++ {
		pos := (home + i) % len(t.slots)
		slot := t.slots[pos]
		if !slot.Occupied || slot.ProbeDistance < i {
			return 0, false
		}
		if slot.Key == key {
			return slot.Location, true
		}
	}
	return 0, false
}

func (t *HashTable) Slots() []Slot {
	out := make([]Slot, len(t.slots))
	copy(out, t.slots)
	return out
}

func (t *HashTable) Delete(key string) bool {
	home := int(Hash(key) % uint64(len(t.slots)))
	pos := -1
	for i := 0; i < len(t.slots); i++ {
		candidate := (home + i) % len(t.slots)
		slot := t.slots[candidate]
		if !slot.Occupied || slot.ProbeDistance < i {
			return false
		}
		if slot.Key == key {
			pos = candidate
			break
		}
	}
	if pos < 0 {
		return false
	}

	t.slots[pos] = Slot{}
	t.count--
	next := (pos + 1) % len(t.slots)
	for t.slots[next].Occupied {
		if t.slots[next].ProbeDistance == 0 {
			break
		}
		t.slots[pos] = t.slots[next]
		t.slots[pos].ProbeDistance--
		t.slots[next] = Slot{}
		pos = next
		next = (next + 1) % len(t.slots)
	}
	return true
}

func (t *HashTable) resize(newCapacity int) error {
	if newCapacity <= len(t.slots) {
		return errors.New("hash table capacity cannot grow further")
	}
	oldSlots := t.slots
	oldCount := t.count
	t.slots = make([]Slot, newCapacity)
	t.count = 0
	for _, slot := range oldSlots {
		if slot.Occupied {
			if err := t.insertRehash(slot.Key, slot.Location); err != nil {
				t.slots = oldSlots
				t.count = oldCount
				return err
			}
		}
	}
	return nil
}

func (t *HashTable) insertRehash(key string, location int) error {
	hash := Hash(key)
	entry := Slot{Occupied: true, Key: key, Location: location, Hash: hash}
	pos := int(hash % uint64(len(t.slots)))
	for i := 0; i < len(t.slots); i++ {
		entry.ProbeDistance = ProbeDistance(entry.Hash, pos, len(t.slots))
		if !t.slots[pos].Occupied {
			t.slots[pos] = entry
			t.count++
			return nil
		}
		currentDistance := ProbeDistance(t.slots[pos].Hash, pos, len(t.slots))
		if entry.ProbeDistance > currentDistance {
			entry, t.slots[pos] = t.slots[pos], entry
		}
		pos = (pos + 1) % len(t.slots)
	}
	return ErrDuplicate
}
