package store

import (
	"fmt"
	"sync"
)

// Store represents the in-memory key-value store with persistence.
type Store struct {
	data sync.Map
	wal  *WAL
}

// NewStore initializes a new Store and replays the WAL if it exists.
func NewStore(logPath string) (*Store, error) {
	wal, err := NewWAL(logPath)
	if err != nil {
		return nil, err
	}

	s := &Store{
		wal: wal,
	}

	// Replay WAL to restore state in sync.Map
	err = wal.Replay(func(cmd, key, value string) {
		switch cmd {
		case "SET":
			s.data.Store(key, value)
		case "DELETE":
			s.data.Delete(key)
		}
	})
	if err != nil {
		return nil, fmt.Errorf("failed to replay WAL: %w", err)
	}

	return s, nil
}

// Set stores a key-value pair and logs the operation.
func (s *Store) Set(key, value string) error {
	if err := s.wal.LogSet(key, value); err != nil {
		return fmt.Errorf("failed to log SET: %w", err)
	}
	s.data.Store(key, value)
	return nil
}

// Get retrieves a value by key.
func (s *Store) Get(key string) (string, bool) {
	val, ok := s.data.Load(key)
	if !ok {
		return "", false
	}
	return val.(string), true
}

// Delete removes a key and logs the operation.
func (s *Store) Delete(key string) error {
	if err := s.wal.LogDelete(key); err != nil {
		return fmt.Errorf("failed to log DELETE: %w", err)
	}
	s.data.Delete(key)
	return nil
}

// Close gracefully closes the storage engine.
func (s *Store) Close() error {
	return s.wal.Close()
}
