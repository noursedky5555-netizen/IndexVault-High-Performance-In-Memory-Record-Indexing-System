package service

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"indexvault/internal/index"
)

func TestPersistentServiceRestoresRecordsAndIDs(t *testing.T) {
	path := filepath.Join(t.TempDir(), "user data", "records.json")
	first, err := NewPersistent(path)
	if err != nil {
		t.Fatal(err)
	}
	removed, err := first.Insert("removed", "Removed", "old data")
	if err != nil {
		t.Fatal(err)
	}
	kept, err := first.Insert("kept", "Kept record", "survives restart")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := first.Delete(removed.Key); err != nil {
		t.Fatal(err)
	}

	reopened, err := NewPersistent(path)
	if err != nil {
		t.Fatal(err)
	}
	if reopened.Count() != 1 {
		t.Fatalf("restored record count = %d, want 1", reopened.Count())
	}
	got, location, err := reopened.Lookup(kept.Key)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != kept.ID || got.Name != kept.Name || got.Data != kept.Data || location != 0 {
		t.Fatalf("restored record = %+v at %d, want ID %d at location 0", got, location, kept.ID)
	}
	next, err := reopened.Insert("next", "Next record", "")
	if err != nil {
		t.Fatal(err)
	}
	if next.ID <= kept.ID {
		t.Fatalf("new record ID %d did not follow restored ID %d", next.ID, kept.ID)
	}
	if err := reopened.Save(); err != nil {
		t.Fatal(err)
	}

	final, err := NewPersistent(path)
	if err != nil {
		t.Fatal(err)
	}
	if final.Count() != 2 {
		t.Fatalf("final restored record count = %d, want 2", final.Count())
	}
	if err := final.Clear(); err != nil {
		t.Fatal(err)
	}
	cleared, err := NewPersistent(path)
	if err != nil {
		t.Fatal(err)
	}
	if cleared.Count() != 0 {
		t.Fatalf("clear was not persisted: count=%d", cleared.Count())
	}
}

func TestPersistentInsertRollsBackWhenSavingFails(t *testing.T) {
	dir := t.TempDir()
	blocker := filepath.Join(dir, "not-a-directory")
	path := filepath.Join(blocker, "records.json")
	svc, err := NewPersistent(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(blocker, []byte("block writes"), 0600); err != nil {
		t.Fatal(err)
	}

	if _, err := svc.Insert("key", "Name", "data"); err == nil {
		t.Fatal("insert succeeded without persisting its record")
	}
	if svc.Count() != 0 || len(svc.Records()) != 0 {
		t.Fatalf("failed persistence left an in-memory record: %+v", svc.Records())
	}
	if _, _, err := svc.Lookup("key"); !errors.Is(err, index.ErrNotFound) {
		t.Fatal("failed persistence left its key in the index")
	}
}

func TestPersistentDeleteRollsBackWhenSavingFails(t *testing.T) {
	dir := t.TempDir()
	parent := filepath.Join(dir, "data")
	path := filepath.Join(parent, "records.json")
	svc, err := NewPersistent(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Insert("key", "Name", "data"); err != nil {
		t.Fatal(err)
	}
	if err := svc.Save(); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path + ".journal"); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(parent); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(parent, []byte("block writes"), 0600); err != nil {
		t.Fatal(err)
	}

	if _, err := svc.Delete("key"); err == nil {
		t.Fatal("delete succeeded without persisting its removal")
	}
	if svc.Count() != 1 {
		t.Fatalf("failed persistence left record count %d, want 1", svc.Count())
	}
	got, _, err := svc.Lookup("key")
	if err != nil || got.Data != "data" {
		t.Fatalf("failed persistence lost the record: %+v, %v", got, err)
	}
}

func TestPersistentSnapshotSkipsAlreadyCompactedJournalEvents(t *testing.T) {
	path := filepath.Join(t.TempDir(), "records.json")
	svc, err := NewPersistent(path)
	if err != nil {
		t.Fatal(err)
	}
	inserted, err := svc.Insert("key", "Name", "data")
	if err != nil {
		t.Fatal(err)
	}
	oldJournal, err := os.ReadFile(path + ".journal")
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.Save(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path+".journal", oldJournal, 0600); err != nil {
		t.Fatal(err)
	}

	reopened, err := NewPersistent(path)
	if err != nil {
		t.Fatal(err)
	}
	if reopened.Count() != 1 {
		t.Fatalf("replayed compacted journal duplicated records: count=%d", reopened.Count())
	}
	got, _, err := reopened.Lookup(inserted.Key)
	if err != nil || got.ID != inserted.ID || got.Data != inserted.Data {
		t.Fatalf("record changed while skipping compacted events: %+v, %v", got, err)
	}
}

func TestPersistentNextIDSurvivesDeletingHighestID(t *testing.T) {
	path := filepath.Join(t.TempDir(), "records.json")
	svc, err := NewPersistent(path)
	if err != nil {
		t.Fatal(err)
	}
	last, err := svc.Insert("last", "Last record", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Delete(last.Key); err != nil {
		t.Fatal(err)
	}
	if err := svc.Save(); err != nil {
		t.Fatal(err)
	}
	reopened, err := NewPersistent(path)
	if err != nil {
		t.Fatal(err)
	}
	next, err := reopened.Insert("next", "Next record", "")
	if err != nil {
		t.Fatal(err)
	}
	if next.ID != last.ID+1 {
		t.Fatalf("new record ID=%d, want %d", next.ID, last.ID+1)
	}
}

func TestPersistentServiceRejectsCorruptFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "records.json")
	corrupt := []byte("{")
	if err := os.WriteFile(path, corrupt, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := NewPersistent(path); err == nil {
		t.Fatal("corrupt persisted data was accepted")
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(corrupt) {
		t.Fatal("corrupt persisted data was overwritten")
	}
}
