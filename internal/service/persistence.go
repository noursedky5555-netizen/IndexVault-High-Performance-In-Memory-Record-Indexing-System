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
	Version int             `json:"version"`
	Records []record.Record `json:"records"`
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
	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return svc, nil
	}
	if err != nil {
		return nil, fmt.Errorf("open saved records at %q: %w", path, err)
	}
	defer file.Close()

	var saved persistenceFile
	decoder := json.NewDecoder(file)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&saved); err != nil {
		return nil, fmt.Errorf("decode saved records at %q: %w", path, err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		if err == nil {
			return nil, fmt.Errorf("decode saved records at %q: multiple JSON values", path)
		}
		return nil, fmt.Errorf("decode saved records at %q: %w", path, err)
	}
	if saved.Version != persistenceVersion {
		return nil, fmt.Errorf("saved records at %q use unsupported format version %d", path, saved.Version)
	}

	records := make([]record.Record, len(saved.Records))
	table := index.NewHashTable(initialIndexCapacity)
	seenIDs := make(map[int]struct{}, len(saved.Records))
	for i, r := range saved.Records {
		r.Key = strings.TrimSpace(r.Key)
		r.Name = strings.TrimSpace(r.Name)
		if r.Key == "" || r.Name == "" {
			return nil, fmt.Errorf("saved record %d has an empty key or name", i+1)
		}
		if r.ID < 1 {
			return nil, fmt.Errorf("saved record %q has invalid ID %d", r.Key, r.ID)
		}
		if _, exists := seenIDs[r.ID]; exists {
			return nil, fmt.Errorf("saved records contain duplicate ID %d", r.ID)
		}
		seenIDs[r.ID] = struct{}{}
		r.Location = i
		if err := table.Insert(r.Key, i); err != nil {
			return nil, fmt.Errorf("restore saved record %q: %w", r.Key, err)
		}
		records[i] = r
	}

	svc.table = table
	svc.storage.ReplaceAll(records)
	return svc, nil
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
		Version: persistenceVersion,
		Records: records,
	}, "", "  ")
	if err != nil {
		return fmt.Errorf("encode saved records: %w", err)
	}

	dir := filepath.Dir(s.persistencePath)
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
	if err := os.Rename(tempPath, s.persistencePath); err != nil {
		return fmt.Errorf("replace saved records at %q: %w", s.persistencePath, err)
	}
	renamed = true
	return nil
}

func (s *IndexService) restoreLocked(records []record.Record) error {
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
	return nil
}
