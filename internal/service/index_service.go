package service

import (
	"encoding/csv"
	"errors"
	"io"
	"os"
	"strings"
	"sync"

	"indexvault/internal/index"
	"indexvault/internal/record"
	"indexvault/internal/storage"
)

var ErrInvalidInput = errors.New("key and name are required")

type Stats struct {
	SuccessfulLookups int
	FailedLookups     int
	SearchHistory     []string
}

type IndexService struct {
	mu      sync.RWMutex
	Table   *index.HashTable
	Storage *storage.Storage
	stats   Stats
}

func New() *IndexService {
	return &IndexService{Table: index.NewHashTable(8), Storage: storage.New()}
}

func (s *IndexService) Insert(key, name, data string) (record.Record, error) {
	key = strings.TrimSpace(key)
	name = strings.TrimSpace(name)
	if key == "" || name == "" {
		return record.Record{}, ErrInvalidInput
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	location := s.Storage.Count()
	r := s.Storage.Add(record.Record{Key: key, Name: name, Data: data, Location: location})
	if err := s.Table.Insert(key, r.Location); err != nil {
		s.Storage.Delete(r.Location)
		return record.Record{}, err
	}
	return r, nil
}

func (s *IndexService) Lookup(key string) (record.Record, int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	location, found := s.Table.Find(strings.TrimSpace(key))
	s.stats.SearchHistory = append(s.stats.SearchHistory, key)
	if found {
		s.stats.SuccessfulLookups++
		r, err := s.Storage.Get(location)
		return r, location, err
	}
	s.stats.FailedLookups++
	return record.Record{}, -1, index.ErrNotFound
}

func (s *IndexService) Delete(key string) (record.Record, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	location, found := s.Table.Find(strings.TrimSpace(key))
	if !found {
		return record.Record{}, index.ErrNotFound
	}
	r, err := s.Storage.Get(location)
	if err != nil {
		return record.Record{}, err
	}
	if err := s.Storage.Delete(location); err != nil {
		return record.Record{}, err
	}
	s.Table.Delete(strings.TrimSpace(key))
	return r, nil
}

func (s *IndexService) Records() []record.Record { return s.Storage.All() }
func (s *IndexService) Count() int               { return s.Storage.Count() }

func (s *IndexService) Stats() Stats {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := s.stats
	out.SearchHistory = append([]string(nil), s.stats.SearchHistory...)
	return out
}

func (s *IndexService) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Table = index.NewHashTable(8)
	s.Storage.Clear()
	s.stats = Stats{}
}

func (s *IndexService) ExportCSV(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	w := csv.NewWriter(f)
	defer w.Flush()
	if err := w.Write([]string{"key", "name", "data"}); err != nil {
		return err
	}
	for _, r := range s.Records() {
		if err := w.Write([]string{r.Key, r.Name, r.Data}); err != nil {
			return err
		}
	}
	return w.Error()
}

func (s *IndexService) ImportCSV(path string) (int, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	r := csv.NewReader(f)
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
		if len(row) < 3 {
			continue
		}
		_, err = s.Insert(row[0], row[1], row[2])
		if err == nil {
			imported++
		}
	}
	return imported, nil
}
