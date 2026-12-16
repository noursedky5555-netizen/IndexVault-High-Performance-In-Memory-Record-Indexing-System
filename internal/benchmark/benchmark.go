package benchmark

import (
	"fmt"
	"runtime"
	"testing"

	"indexvault/internal/index"
)

const (
	DefaultDatasetSize = 10000
)

type Measurement struct {
	Name       string
	NsPerOp    float64
	Operations int
}

type Result struct {
	DatasetSize int
	Measures    []Measurement
}

var lookupSink int

func Run(datasetSize int) (Result, error) {
	if datasetSize < 1 {
		return Result{}, fmt.Errorf("dataset size must be positive")
	}

	keys := make([]string, datasetSize)
	table := index.NewHashTable(datasetSize)
	builtin := make(map[string]int, datasetSize)
	for i := range keys {
		key := fmt.Sprintf("record-%06d", i)
		keys[i] = key
		if err := table.Insert(key, i); err != nil {
			return Result{}, fmt.Errorf("populate custom index: %w", err)
		}
		builtin[key] = i
	}

	run := func(lookup func(string) int) testing.BenchmarkResult {
		return testing.Benchmark(func(b *testing.B) {
			sum := 0
			keyIndex := 0
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				sum += lookup(keys[keyIndex])
				keyIndex = (keyIndex + 7919) % datasetSize
			}
			lookupSink = sum
			runtime.KeepAlive(sum)
		})
	}

	custom := run(func(key string) int {
		location, ok := table.Find(key)
		if !ok {
			return -1
		}
		return location
	})
	mapped := run(func(key string) int { return builtin[key] })
	linear := run(func(key string) int {
		for i, candidate := range keys {
			if candidate == key {
				return i
			}
		}
		return -1
	})

	return Result{
		DatasetSize: datasetSize,
		Measures: []Measurement{
			{Name: "Robin Hood index", NsPerOp: float64(custom.NsPerOp()), Operations: custom.N},
			{Name: "Go map", NsPerOp: float64(mapped.NsPerOp()), Operations: mapped.N},
			{Name: "Linear search", NsPerOp: float64(linear.NsPerOp()), Operations: linear.N},
		},
	}, nil
}
