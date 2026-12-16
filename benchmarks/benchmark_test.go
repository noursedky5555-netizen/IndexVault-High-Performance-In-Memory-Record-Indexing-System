package benchmarks

import (
	"fmt"
	"testing"

	"indexvault/internal/index"
)

func benchmarkInsert(b *testing.B, size int) {
	table := index.NewHashTable(size)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = table.Insert(fmt.Sprintf("K%d", i), i)
	}
}
func BenchmarkRobinHoodInsert1000(b *testing.B) { benchmarkInsert(b, 2048) }

func benchmarkLookup(b *testing.B, size int) {
	table := index.NewHashTable(size)
	for i := 0; i < size/2; i++ {
		_ = table.Insert(fmt.Sprintf("K%d", i), i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = table.Find(fmt.Sprintf("K%d", i%(size/2)))
	}
}
func BenchmarkRobinHoodLookup10000(b *testing.B) { benchmarkLookup(b, 20000) }

func BenchmarkBuiltInMapLookup10000(b *testing.B) {
	m := make(map[string]int)
	for i := 0; i < 10000; i++ {
		m[fmt.Sprintf("K%d", i)] = i
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = m[fmt.Sprintf("K%d", i%10000)]
	}
}

func BenchmarkLinearSearchLookup10000(b *testing.B) {
	keys := make([]string, 10000)
	for i := range keys {
		keys[i] = fmt.Sprintf("K%d", i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		target := fmt.Sprintf("K%d", i%10000)
		for _, key := range keys {
			if key == target {
				break
			}
		}
	}
}
