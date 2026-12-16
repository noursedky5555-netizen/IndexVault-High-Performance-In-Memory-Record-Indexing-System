package index

// ProbeDistance returns the number of steps from the hash position to pos.
func ProbeDistance(hash uint64, pos, capacity int) int {
	home := int(hash % uint64(capacity))
	return (pos - home + capacity) % capacity
}
