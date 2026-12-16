package tests

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"indexvault/internal/index"
	"indexvault/internal/service"
)

func TestServiceInsertLookupDelete(t *testing.T) {
	s := service.New()
	r, err := s.Insert("A1", "Nour", "Engineer")
	if err != nil {
		t.Fatal(err)
	}
	if r.Key != "A1" {
		t.Fatalf("unexpected record: %+v", r)
	}
	if _, err := s.Insert("A1", "Duplicate", ""); err != index.ErrDuplicate {
		t.Fatalf("expected duplicate, got %v", err)
	}
	got, _, err := s.Lookup("A1")
	if err != nil || got.Name != "Nour" {
		t.Fatalf("lookup failed: %+v %v", got, err)
	}
	deleted, err := s.Delete("A1")
	if err != nil || deleted.Key != "A1" {
		t.Fatalf("delete failed: %+v %v", deleted, err)
	}
	if _, _, err := s.Lookup("A1"); err != index.ErrNotFound {
		t.Fatalf("deleted key found: %v", err)
	}
}

func TestResizePreservesData(t *testing.T) {
	s := service.New()
	_, initialCapacity, _ := s.IndexMetrics()
	if initialCapacity != 16 {
		t.Fatalf("initial capacity=%d, want 16", initialCapacity)
	}
	for i := 0; i < 100; i++ {
		if _, err := s.Insert(fmt.Sprintf("K%d", i), fmt.Sprintf("Name%d", i), "data"); err != nil {
			t.Fatal(err)
		}
	}
	_, capacity, _ := s.IndexMetrics()
	if capacity < 128 {
		t.Fatalf("index did not resize: %d", capacity)
	}
	for i := 0; i < 100; i++ {
		if _, _, err := s.Lookup(fmt.Sprintf("K%d", i)); err != nil {
			t.Fatalf("key lost after resize: %v", err)
		}
	}
}

func TestResizeAtSeventyPercentThreshold(t *testing.T) {
	table := index.NewHashTable(10)
	for i := 0; i < 6; i++ {
		if err := table.Insert(fmt.Sprintf("before-%d", i), i); err != nil {
			t.Fatal(err)
		}
	}
	if table.Capacity() != 10 {
		t.Fatalf("capacity at 60%% load=%d, want 10", table.Capacity())
	}
	if err := table.Insert("threshold", 6); err != nil {
		t.Fatal(err)
	}
	if table.Capacity() != 20 {
		t.Fatalf("capacity at 70%% threshold=%d, want 20", table.Capacity())
	}
	if table.Count() != 7 {
		t.Fatalf("record count after resize=%d, want 7", table.Count())
	}
	for i := 0; i < 6; i++ {
		if location, found := table.Find(fmt.Sprintf("before-%d", i)); !found || location != i {
			t.Fatalf("record %d lost during resize: location=%d found=%v", i, location, found)
		}
	}
	if location, found := table.Find("threshold"); !found || location != 6 {
		t.Fatalf("threshold record lost during resize: location=%d found=%v", location, found)
	}
}

func TestCollisionsAndDeleteShift(t *testing.T) {
	table := index.NewHashTable(8)
	keys := []string{"alpha", "beta", "gamma", "delta", "epsilon"}
	for i, key := range keys {
		if err := table.Insert(key, i); err != nil {
			t.Fatal(err)
		}
	}
	if !table.Delete("beta") {
		t.Fatal("beta was not deleted")
	}
	for _, key := range []string{"alpha", "gamma", "delta", "epsilon"} {
		if _, ok := table.Find(key); !ok {
			t.Fatalf("%s missing after deletion", key)
		}
	}
	if _, ok := table.Find("beta"); ok {
		t.Fatal("beta found after deletion")
	}
	if err := table.Insert("zeta", 99); err != nil {
		t.Fatal(err)
	}
}

func TestRobinHoodDisplacementAndDuplicateAtomicity(t *testing.T) {
	table := index.NewHashTable(16)
	keysAt := func(home, count int) []string {
		keys := make([]string, 0, count)
		for i := 0; len(keys) < count; i++ {
			key := fmt.Sprintf("home-%d-key-%d", home, i)
			if int(index.Hash(key)%16) == home {
				keys = append(keys, key)
			}
		}
		return keys
	}
	homeZero := keysAt(0, 3)
	homeOne := keysAt(1, 1)
	for location, key := range []string{homeZero[0], homeZero[1], homeOne[0], homeZero[2]} {
		if err := table.Insert(key, location); err != nil {
			t.Fatal(err)
		}
	}
	slots := table.Slots()
	if slots[2].Key != homeZero[2] || slots[2].ProbeDistance != 2 {
		t.Fatalf("expected incoming key to displace shorter-probe entry at slot 2: %+v", slots[2])
	}
	if slots[3].Key != homeOne[0] || slots[3].ProbeDistance != 2 {
		t.Fatalf("displaced entry has incorrect distance: %+v", slots[3])
	}
	before := table.Slots()
	if err := table.Insert(homeZero[2], 99); err != index.ErrDuplicate {
		t.Fatalf("expected duplicate key error, got %v", err)
	}
	for i, slot := range table.Slots() {
		if slot != before[i] {
			t.Fatalf("duplicate insert modified slot %d", i)
		}
	}
	for location, key := range []string{homeZero[0], homeZero[1], homeOne[0], homeZero[2]} {
		got, found := table.Find(key)
		if !found || got != location {
			t.Fatalf("lookup for %q = %d, %v; want %d", key, got, found, location)
		}
	}
}

func TestBackwardShiftAcrossWraparound(t *testing.T) {
	table := index.NewHashTable(16)
	keyForHome := func(home int, prefix string) string {
		for i := 0; ; i++ {
			key := fmt.Sprintf("%s-%d", prefix, i)
			if int(index.Hash(key)%16) == home {
				return key
			}
		}
	}
	a, b := keyForHome(15, "wrap-a"), keyForHome(15, "wrap-b")
	c, d := keyForHome(15, "wrap-c"), keyForHome(0, "wrap-d")
	for i, key := range []string{a, b, d, c} {
		if err := table.Insert(key, i); err != nil {
			t.Fatal(err)
		}
	}
	if !table.Delete(b) {
		t.Fatal("expected wrapped cluster key deletion")
	}
	for _, key := range []string{a, c, d} {
		if _, found := table.Find(key); !found {
			t.Fatalf("key %q lost while shifting across capacity boundary", key)
		}
	}
}

func TestEmptyAndLargeIndex(t *testing.T) {
	s := service.New()
	if s.Count() != 0 {
		t.Fatal("new index is not empty")
	}
	if _, _, err := s.Lookup("missing"); err == nil {
		t.Fatal("missing lookup succeeded")
	}
	for i := 0; i < 5000; i++ {
		if _, err := s.Insert(fmt.Sprintf("record-%05d", i), "Generated", ""); err != nil {
			t.Fatal(err)
		}
	}
	if s.Count() != 5000 {
		t.Fatalf("count=%d", s.Count())
	}
}

func TestCSVImportExport(t *testing.T) {
	first := service.New()
	if _, err := first.Insert("csv-1", "Record One", "includes, a comma"); err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	if err := first.ExportCSVTo(&output); err != nil {
		t.Fatal(err)
	}

	second := service.New()
	count, err := second.ImportCSVFrom(strings.NewReader(output.String()))
	if err != nil || count != 1 {
		t.Fatalf("CSV import = %d, %v", count, err)
	}
	got, _, err := second.Lookup("csv-1")
	if err != nil || got.Data != "includes, a comma" {
		t.Fatalf("CSV round trip lost record data: %+v, %v", got, err)
	}
	if _, err := second.ImportCSVFrom(strings.NewReader(output.String())); err != index.ErrDuplicate {
		t.Fatalf("duplicate CSV record was not reported: %v", err)
	}
}
