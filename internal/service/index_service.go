package service

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"

	"indexvault/internal/index"
	"indexvault/internal/record"
	"indexvault/internal/storage"
)

var ErrInvalidInput = errors.New("key and name are required")

const initialIndexCapacity = 16

type Stats struct {
	SuccessfulLookups int
	FailedLookups     int
	SearchHistory     []string
}

type IndexService struct {
	mu              sync.RWMutex
	table           *index.HashTable
	storage         *storage.Storage
	stats           Stats
	persistencePath string
	sequence        uint64
}

func New() *IndexService {
	return &IndexService{table: index.NewHashTable(initialIndexCapacity), storage: storage.New()}
}

func (s *IndexService) Insert(key, name, data string) (record.Record, error) {
	key = strings.TrimSpace(key)
	name = strings.TrimSpace(name)
	if key == "" || name == "" {
		return record.Record{}, ErrInvalidInput
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, found := s.table.Find(key); found {
		return record.Record{}, index.ErrDuplicate
	}
	r := s.storage.Add(record.Record{Key: key, Name: name, Data: data})
	if err := s.table.Insert(key, r.Location); err != nil {
		if rollbackErr := s.storage.Delete(r.Location); rollbackErr != nil {
			return record.Record{}, errors.Join(err, rollbackErr)
		}
		return record.Record{}, err
	}
	if err := s.appendJournalLocked(journalEvent{Operation: "insert", Record: &r}); err != nil {
		if !s.table.Delete(key) {
			return record.Record{}, errors.Join(err, errors.New("rollback could not remove the inserted index entry"))
		}
		if rollbackErr := s.storage.Delete(r.Location); rollbackErr != nil {
			return record.Record{}, errors.Join(err, fmt.Errorf("rollback inserted record: %w", rollbackErr))
		}
		return record.Record{}, err
	}
	return r, nil
}

func (s *IndexService) Lookup(key string) (record.Record, int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key = strings.TrimSpace(key)
	location, found := s.table.Find(key)
	s.stats.SearchHistory = append(s.stats.SearchHistory, key)
	if found {
		s.stats.SuccessfulLookups++
		r, err := s.storage.Get(location)
		return r, location, err
	}
	s.stats.FailedLookups++
	return record.Record{}, -1, index.ErrNotFound
}

func (s *IndexService) Delete(key string) (record.Record, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key = strings.TrimSpace(key)
	location, found := s.table.Find(key)
	if !found {
		return record.Record{}, index.ErrNotFound
	}
	r, err := s.storage.Get(location)
	if err != nil {
		return record.Record{}, err
	}
	if !s.table.Delete(key) {
		return record.Record{}, index.ErrNotFound
	}
	if err := s.storage.Delete(location); err != nil {
		return record.Record{}, err
	}
	if err := s.appendJournalLocked(journalEvent{Operation: "delete", Key: key}); err != nil {
		if rollbackErr := s.storage.Restore(location, r); rollbackErr != nil {
			return record.Record{}, errors.Join(err, fmt.Errorf("restore deleted record: %w", rollbackErr))
		}
		if rollbackErr := s.table.Insert(key, location); rollbackErr != nil {
			return record.Record{}, errors.Join(err, fmt.Errorf("restore deleted index entry: %w", rollbackErr))
		}
		return record.Record{}, err
	}
	return r, nil
}

func (s *IndexService) Records() []record.Record {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.storage.All()
}

func (s *IndexService) Count() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.storage.Count()
}

func (s *IndexService) IndexMetrics() (count, capacity int, load float64) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.table.Count(), s.table.Capacity(), s.table.LoadFactor()
}

func (s *IndexService) IndexSlots() []index.Slot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.table.Slots()
}

func (s *IndexService) Stats() Stats {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := s.stats
	out.SearchHistory = append([]string(nil), s.stats.SearchHistory...)
	return out
}

func (s *IndexService) Clear() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	before := s.storage.All()
	beforeNextID := s.storage.NextID()
	beforeStats := s.stats
	s.table = index.NewHashTable(initialIndexCapacity)
	s.storage.Clear()
	s.stats = Stats{}
	if err := s.appendJournalLocked(journalEvent{Operation: "clear"}); err != nil {
		if rollbackErr := s.restoreLocked(before, beforeNextID); rollbackErr != nil {
			return errors.Join(err, fmt.Errorf("restore in-memory records: %w", rollbackErr))
		}
		s.stats = beforeStats
		return err
	}
	return nil
}

func (s *IndexService) ExportCSV(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	writeErr := s.ExportCSVTo(f)
	closeErr := f.Close()
	return errors.Join(writeErr, closeErr)
}

func (s *IndexService) ExportCSVTo(output io.Writer) error {
	w := csv.NewWriter(output)
	if err := w.Write([]string{"key", "name", "data"}); err != nil {
		return err
	}
	for _, r := range s.Records() {
		if err := w.Write([]string{r.Key, r.Name, r.Data}); err != nil {
			return err
		}
	}
	w.Flush()
	return w.Error()
}

func (s *IndexService) ImportCSV(path string) (int, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	count, importErr := s.ImportCSVFrom(f)
	closeErr := f.Close()
	return count, errors.Join(importErr, closeErr)
}

func (s *IndexService) ImportCSVFrom(input io.Reader) (int, error) {
	r := csv.NewReader(input)
	header, err := r.Read()
	if err != nil {
		return 0, err
	}
	if len(header) < 3 {
		return 0, errors.New("CSV must contain key,name,data columns")
	}
	imported := 0
	for {
		row, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return imported, err
		}
		if len(row) != 3 {
			return imported, errors.New("CSV records must contain key,name,data columns")
		}
		_, err = s.Insert(row[0], row[1], row[2])
		if err != nil {
			return imported, err
		}
		imported++
	}
	return imported, nil
}
