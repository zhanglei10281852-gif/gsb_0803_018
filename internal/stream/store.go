package stream

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

type Store interface {
	Load() (Snapshot, error)
	Save(Snapshot) error
}

type FileStore struct {
	Path string
}

func (s FileStore) Load() (Snapshot, error) {
	data, err := os.ReadFile(s.Path)
	if errors.Is(err, os.ErrNotExist) {
		return EmptySnapshot(), nil
	}
	if err != nil {
		return Snapshot{}, err
	}

	var snapshot Snapshot
	if err := json.Unmarshal(data, &snapshot); err != nil {
		return Snapshot{}, err
	}
	if snapshot.Streams == nil {
		snapshot.Streams = make(map[string]*StreamState)
	}
	return snapshot, nil
}

func (s FileStore) Save(snapshot Snapshot) error {
	data, err := json.MarshalIndent(snapshot, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.Path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(s.Path, data, 0o644)
}

type MemoryStore struct {
	Snapshot Snapshot
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{Snapshot: EmptySnapshot()}
}

func (s *MemoryStore) Load() (Snapshot, error) {
	return cloneSnapshot(s.Snapshot), nil
}

func (s *MemoryStore) Save(snapshot Snapshot) error {
	s.Snapshot = cloneSnapshot(snapshot)
	return nil
}

func cloneSnapshot(snapshot Snapshot) Snapshot {
	data, _ := json.Marshal(snapshot)
	var result Snapshot
	_ = json.Unmarshal(data, &result)
	if result.Streams == nil {
		result.Streams = make(map[string]*StreamState)
	}
	return result
}
