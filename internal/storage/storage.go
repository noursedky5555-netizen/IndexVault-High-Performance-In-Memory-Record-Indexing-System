package storage

import (
	"errors"
	"sync"

	"indexvault/internal/record"
)

var ErrNotFound = errors.New("record not found")

type Storage struct {
	mu      sync.RWMutex
	records []record.Record
	nextID  int
	count   int
}

func New() *Storage { return &Storage{records: make([]record.Record, 0)} }

func (s *Storage) Add(r record.Record) record.Record {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextID++
	r.ID = s.nextID
	r.Location = len(s.records)
	s.records = append(s.records, r)
	s.count++
	return r
}

func (s *Storage) Get(location int) (record.Record, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if location < 0 || location >= len(s.records) {
		return record.Record{}, ErrNotFound
	}
	r := s.records[location]
	if r.Key == "" {
		return record.Record{}, ErrNotFound
	}
	return r, nil
}

func (s *Storage) Delete(location int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if location < 0 || location >= len(s.records) {
		return ErrNotFound
	}
	if s.records[location].Key == "" {
		return ErrNotFound
	}
	s.records[location].Key = ""
	s.count--
	return nil
}

func (s *Storage) All() []record.Record {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]record.Record, 0)
	for _, r := range s.records {
		if r.Key != "" {
			out = append(out, r)
		}
	}
	return out
}

func (s *Storage) Count() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.count
}

func (s *Storage) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.records = s.records[:0]
	s.nextID = 0
	s.count = 0
}

func (s *Storage) ReplaceAll(records []record.Record) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.records = make([]record.Record, len(records))
	s.nextID = 0
	s.count = len(records)
	for i, r := range records {
		r.Location = i
		s.records[i] = r
		if r.ID > s.nextID {
			s.nextID = r.ID
		}
	}
}
