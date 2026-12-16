package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"indexvault/internal/index"
	"indexvault/internal/record"
)

const persistenceVersion = 1

type persistenceFile struct {
	Version  int             `json:"version"`
	Sequence uint64          `json:"sequence,omitempty"`
	NextID   int             `json:"next_id,omitempty"`
	Records  []record.Record `json:"records"`
}

type journalEvent struct {
	Sequence  uint64         `json:"sequence"`
	Operation string         `json:"operation"`
	Record    *record.Record `json:"record,omitempty"`
	Key       string         `json:"key,omitempty"`
}

func DefaultDataFilePath() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("find the user configuration directory: %w", err)
	}
	if strings.TrimSpace(configDir) == "" {
		return "", errors.New("user configuration directory is empty")
	}
	return filepath.Join(configDir, "IndexVault", "records.json"), nil
}

func NewPersistent(path string) (*IndexService, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil, errors.New("data file path is required")
	}
	svc := New()
	svc.persistencePath = path

	saved, found, err := readSnapshot(path)
	if err != nil {
		return nil, err
	}
	if found {
		if err := svc.loadSnapshot(saved); err != nil {
			return nil, fmt.Errorf("restore saved records at %q: %w", path, err)
		}
	}
	if err := svc.replayJournal(); err != nil {
		return nil, err
	}
	if err := svc.restoreLocked(svc.storage.All(), svc.storage.NextID()); err != nil {
		return nil, fmt.Errorf("compact restored records: %w", err)
	}
	return svc, nil
}

func readSnapshot(path string) (persistenceFile, bool, error) {
	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return persistenceFile{}, false, nil
	}
	if err != nil {
		return persistenceFile{}, false, fmt.Errorf("open saved records at %q: %w", path, err)
	}
	defer file.Close()

	var saved persistenceFile
	decoder := json.NewDecoder(file)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&saved); err != nil {
		return persistenceFile{}, false, fmt.Errorf("decode saved records at %q: %w", path, err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		if err == nil {
			return persistenceFile{}, false, fmt.Errorf("decode saved records at %q: multiple JSON values", path)
		}
		return persistenceFile{}, false, fmt.Errorf("decode saved records at %q: %w", path, err)
	}
	if saved.Version != persistenceVersion {
		return persistenceFile{}, false, fmt.Errorf("saved records at %q use unsupported format version %d", path, saved.Version)
	}
	return saved, true, nil
}

func (s *IndexService) loadSnapshot(saved persistenceFile) error {
	records := make([]record.Record, len(saved.Records))
	table := index.NewHashTable(initialIndexCapacity)
	seenIDs := make(map[int]struct{}, len(saved.Records))
	for i, r := range saved.Records {
		r.Key = strings.TrimSpace(r.Key)
		r.Name = strings.TrimSpace(r.Name)
		if r.Key == "" || r.Name == "" {
			return fmt.Errorf("saved record %d has an empty key or name", i+1)
		}
		if r.ID < 1 {
			return fmt.Errorf("saved record %q has invalid ID %d", r.Key, r.ID)
		}
		if _, exists := seenIDs[r.ID]; exists {
			return fmt.Errorf("saved records contain duplicate ID %d", r.ID)
		}
		seenIDs[r.ID] = struct{}{}
		r.Location = i
		if err := table.Insert(r.Key, i); err != nil {
			return fmt.Errorf("restore saved record %q: %w", r.Key, err)
		}
		records[i] = r
	}

	s.table = table
	s.storage.ReplaceAll(records)
	if saved.NextID > 0 {
		if err := s.storage.SetNextID(saved.NextID); err != nil {
			return fmt.Errorf("restore next record ID: %w", err)
		}
	}
	s.sequence = saved.Sequence
	return nil
}

func (s *IndexService) replayJournal() error {
	path := s.persistencePath + ".journal"
	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("open record journal at %q: %w", path, err)
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	decoder.DisallowUnknownFields()
	var previous uint64
	first := true
	for {
		var event journalEvent
		if err := decoder.Decode(&event); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return fmt.Errorf("decode record journal at %q: %w", path, err)
		}
		if event.Sequence == 0 {
			return fmt.Errorf("record journal at %q contains an invalid sequence number", path)
		}
		if first {
			if event.Sequence != 1 && event.Sequence != s.sequence+1 {
				return fmt.Errorf("record journal at %q starts at unexpected sequence %d", path, event.Sequence)
			}
			first = false
		} else if event.Sequence != previous+1 {
			return fmt.Errorf("record journal at %q has a sequence gap before %d", path, event.Sequence)
		}
		previous = event.Sequence
		if event.Sequence <= s.sequence {
			continue
		}
		if event.Sequence != s.sequence+1 {
			return fmt.Errorf("record journal at %q is missing sequence %d", path, s.sequence+1)
		}
		if err := s.applyJournalEvent(event); err != nil {
			return fmt.Errorf("replay journal sequence %d: %w", event.Sequence, err)
		}
		s.sequence = event.Sequence
	}
	return nil
}

func (s *IndexService) applyJournalEvent(event journalEvent) error {
	switch event.Operation {
	case "insert":
		if event.Record == nil {
			return errors.New("insert event has no record")
		}
		r := *event.Record
		r.Key = strings.TrimSpace(r.Key)
		r.Name = strings.TrimSpace(r.Name)
		if r.Key == "" || r.Name == "" {
			return errors.New("insert event has an empty key or name")
		}
		restored, err := s.storage.AddRestored(r)
		if err != nil {
			return err
		}
		if err := s.table.Insert(restored.Key, restored.Location); err != nil {
			if rollbackErr := s.storage.Delete(restored.Location); rollbackErr != nil {
				return errors.Join(err, fmt.Errorf("remove unindexed restored record: %w", rollbackErr))
			}
			return err
		}
	case "delete":
		location, found := s.table.Find(event.Key)
		if !found {
			return fmt.Errorf("delete event references missing key %q", event.Key)
		}
		if !s.table.Delete(event.Key) {
			return fmt.Errorf("delete event could not remove key %q", event.Key)
		}
		if err := s.storage.Delete(location); err != nil {
			return fmt.Errorf("delete record %q from storage: %w", event.Key, err)
		}
	case "clear":
		s.table = index.NewHashTable(initialIndexCapacity)
		s.storage.Clear()
		s.stats = Stats{}
	default:
		return fmt.Errorf("unknown journal operation %q", event.Operation)
	}
	return nil
}

func (s *IndexService) Save() error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.persistLocked()
}

func (s *IndexService) persistLocked() error {
	if s.persistencePath == "" {
		return nil
	}
	records := s.storage.All()
	for i := range records {
		records[i].Location = i
	}
	data, err := json.MarshalIndent(persistenceFile{
		Version:  persistenceVersion,
		Sequence: s.sequence,
		NextID:   s.storage.NextID(),
		Records:  records,
	}, "", "  ")
	if err != nil {
		return fmt.Errorf("encode saved records: %w", err)
	}
	if err := atomicWrite(s.persistencePath, append(data, '\n')); err != nil {
		return fmt.Errorf("write saved records at %q: %w", s.persistencePath, err)
	}
	if err := atomicWrite(s.persistencePath+".journal", nil); err != nil {
		return fmt.Errorf("clear record journal after saving snapshot: %w", err)
	}
	return nil
}

func (s *IndexService) appendJournalLocked(event journalEvent) error {
	if s.persistencePath == "" {
		return nil
	}
	event.Sequence = s.sequence + 1
	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("encode journal event: %w", err)
	}
	data = append(data, '\n')
	path := s.persistencePath + ".journal"
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("create journal directory %q: %w", dir, err)
	}
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		return fmt.Errorf("open record journal %q: %w", path, err)
	}
	offset, err := file.Seek(0, io.SeekEnd)
	if err != nil {
		return errors.Join(fmt.Errorf("seek record journal %q: %w", path, err), file.Close())
	}
	written, writeErr := file.Write(data)
	if writeErr == nil && written != len(data) {
		writeErr = io.ErrShortWrite
	}
	if writeErr == nil {
		writeErr = file.Sync()
	}
	closeErr := file.Close()
	if writeErr != nil || closeErr != nil {
		rollbackErr := truncateJournal(path, offset)
		return errors.Join(
			fmt.Errorf("append record journal %q: %w", path, errors.Join(writeErr, closeErr)),
			rollbackErr,
		)
	}
	s.sequence = event.Sequence
	return nil
}

func truncateJournal(path string, size int64) error {
	file, err := os.OpenFile(path, os.O_WRONLY, 0600)
	if err != nil {
		return fmt.Errorf("reopen journal for rollback: %w", err)
	}
	truncateErr := file.Truncate(size)
	var syncErr error
	if truncateErr == nil {
		syncErr = file.Sync()
	}
	closeErr := file.Close()
	return errors.Join(truncateErr, syncErr, closeErr)
}

func atomicWrite(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("create data directory %q: %w", dir, err)
	}
	temp, err := os.CreateTemp(dir, ".indexvault-records-*.tmp")
	if err != nil {
		return fmt.Errorf("create temporary data file: %w", err)
	}
	tempPath := temp.Name()
	closed := false
	renamed := false
	defer func() {
		if !closed {
			_ = temp.Close()
		}
		if !renamed {
			_ = os.Remove(tempPath)
		}
	}()
	if _, err := temp.Write(data); err != nil {
		return fmt.Errorf("write temporary data file: %w", err)
	}
	if err := temp.Sync(); err != nil {
		return fmt.Errorf("flush temporary data file: %w", err)
	}
	if err := temp.Close(); err != nil {
		closed = true
		return fmt.Errorf("close temporary data file: %w", err)
	}
	closed = true
	if err := os.Rename(tempPath, path); err != nil {
		return fmt.Errorf("replace data file %q: %w", path, err)
	}
	renamed = true
	return nil
}

func (s *IndexService) restoreLocked(records []record.Record, nextID int) error {
	table := index.NewHashTable(initialIndexCapacity)
	restored := make([]record.Record, len(records))
	for i, r := range records {
		r.Location = i
		if err := table.Insert(r.Key, i); err != nil {
			return err
		}
		restored[i] = r
	}
	s.table = table
	s.storage.ReplaceAll(restored)
	return s.storage.SetNextID(nextID)
}
