package benchmarks

import (
	"fmt"
	"runtime"
	"testing"

	"indexvault/internal/index"
	"indexvault/internal/record"
	"indexvault/internal/storage"
)

var indexLookupSink int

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

func BenchmarkRobinHoodLookupByRecordCount(b *testing.B) {
	sizes := []struct {
		name string
		size int
	}{
		{name: "1K", size: 1_000},
		{name: "10K", size: 10_000},
		{name: "100K", size: 100_000},
		{name: "500K", size: 500_000},
		{name: "1M", size: 1_000_000},
	}

	for _, dataset := range sizes {
		dataset := dataset
		var table *index.HashTable
		var records *storage.Storage
		var keys []string

		b.Run(dataset.name, func(b *testing.B) {
			if table == nil {
				table = index.NewHashTable(16)
				records = storage.New()
				keys = make([]string, dataset.size)
				for i := range keys {
					key := fmt.Sprintf("record-%07d", i)
					stored := records.Add(record.Record{Key: key, Name: key})
					if err := table.Insert(stored.Key, stored.Location); err != nil {
						b.Fatalf("insert record %d: %v", i, err)
					}
					keys[i] = key
				}

				if table.Count() != dataset.size || records.Count() != dataset.size {
					b.Fatalf("built table/storage counts = %d/%d, want %d", table.Count(), records.Count(), dataset.size)
				}
				for i, key := range keys {
					location, found := table.Find(key)
					if !found || location != i {
						b.Fatalf("index lookup for %q = %d, %v; want location %d", key, location, found, i)
					}
					stored, err := records.Get(location)
					if err != nil || stored.Key != key || stored.ID != i+1 {
						b.Fatalf("storage lookup for %q = %+v, %v", key, stored, err)
					}
				}
			}

			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				location, _ := table.Find(keys[i%len(keys)])
				indexLookupSink = location
			}
			b.StopTimer()
			b.ReportMetric(float64(dataset.size), "records")
			b.ReportMetric(float64(table.Capacity()), "slots")
			b.ReportMetric(table.LoadFactor()*100, "load_pct")
		})
		table = nil
		records = nil
		keys = nil
		runtime.GC()
	}
}
