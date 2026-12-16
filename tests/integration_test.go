package tests

import (
	"fmt"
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
	for i := 0; i < 100; i++ {
		if _, err := s.Insert(fmt.Sprintf("K%d", i), fmt.Sprintf("Name%d", i), "data"); err != nil {
			t.Fatal(err)
		}
	}
	if s.Table.Capacity() < 128 {
		t.Fatalf("index did not resize: %d", s.Table.Capacity())
	}
	for i := 0; i < 100; i++ {
		if _, _, err := s.Lookup(fmt.Sprintf("K%d", i)); err != nil {
			t.Fatalf("key lost after resize: %v", err)
		}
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
