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
	if t.LoadFactor() >= t.maxLoad {
		t.resize(len(t.slots) * 2)
	}
	home := int(Hash(key) % uint64(len(t.slots)))
	entry := Slot{Occupied: true, Key: key, Location: location, Hash: Hash(key), ProbeDistance: 0}

	for i := 0; i < len(t.slots); i++ {
		entry.ProbeDistance = i
		pos := (home + i) % len(t.slots)
		if !t.slots[pos].Occupied {
			t.slots[pos] = entry
			t.count++
			return nil
		}
		if t.slots[pos].Key == key {
			return ErrDuplicate
		}
		currentDistance := (pos - int(t.slots[pos].Hash%uint64(len(t.slots))) + len(t.slots)) % len(t.slots)
		if entry.ProbeDistance > currentDistance {
			entry, t.slots[pos] = t.slots[pos], entry
		}
	}
	return ErrDuplicate
}

func (t *HashTable) Find(key string) (int, bool) {
	home := int(Hash(key) % uint64(len(t.slots)))
	for i := 0; i < len(t.slots); i++ {
		pos := (home + i) % len(t.slots)
		if !t.slots[pos].Occupied {
			return 0, false
		}
		if t.slots[pos].Key == key {
			return t.slots[pos].Location, true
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
		if !t.slots[candidate].Occupied {
			return false
		}
		if t.slots[candidate].Key == key {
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
		homeNext := int(t.slots[next].Hash % uint64(len(t.slots)))
		if (next-homeNext+len(t.slots))%len(t.slots) == 0 {
			break
		}
		t.slots[pos] = t.slots[next]
		t.slots[pos].ProbeDistance = (pos - homeNext + len(t.slots)) % len(t.slots)
		t.slots[next] = Slot{}
		pos = next
		next = (next + 1) % len(t.slots)
	}
	return true
}

func (t *HashTable) resize(newCapacity int) {
	oldSlots := t.slots
	t.slots = make([]Slot, newCapacity)
	t.count = 0
	for _, slot := range oldSlots {
		if slot.Occupied {
			_ = t.insertRehash(slot.Key, slot.Location)
		}
	}
}

func (t *HashTable) insertRehash(key string, location int) error {
	home := int(Hash(key) % uint64(len(t.slots)))
	entry := Slot{Occupied: true, Key: key, Location: location, Hash: Hash(key)}
	for i := 0; i < len(t.slots); i++ {
		entry.ProbeDistance = i
		pos := (home + i) % len(t.slots)
		if !t.slots[pos].Occupied {
			t.slots[pos] = entry
			t.count++
			return nil
		}
		currentDistance := (pos - int(t.slots[pos].Hash%uint64(len(t.slots))) + len(t.slots)) % len(t.slots)
		if entry.ProbeDistance > currentDistance {
			entry, t.slots[pos] = t.slots[pos], entry
		}
	}
	return ErrDuplicate
}
