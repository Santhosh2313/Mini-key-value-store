package store

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"sync"
)

// WAL handles write-ahead logging for durability.
type WAL struct {
	file *os.File
	mu   sync.Mutex
}

// NewWAL opens or creates a WAL file at the given path.
func NewWAL(path string) (*WAL, error) {
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		return nil, fmt.Errorf("failed to open WAL file: %w", err)
	}
	return &WAL{file: file}, nil
}

// LogSet records a SET operation.
func (w *WAL) LogSet(key, value string) error {
	return w.write(fmt.Sprintf("SET %s %s\n", key, value))
}

// LogDelete records a DELETE operation.
func (w *WAL) LogDelete(key string) error {
	return w.write(fmt.Sprintf("DELETE %s\n", key))
}

func (w *WAL) write(line string) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if _, err := w.file.WriteString(line); err != nil {
		return err
	}
	return w.file.Sync()
}

// Replay reads the log and applies operations to the provided store.
func (w *WAL) Replay(apply func(cmd, key, value string)) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if _, err := w.file.Seek(0, 0); err != nil {
		return err
	}

	scanner := bufio.NewScanner(w.file)
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.SplitN(line, " ", 3)
		if len(parts) < 2 {
			continue
		}
		
		cmd := parts[0]
		key := parts[1]
		val := ""
		if len(parts) > 2 {
			val = parts[2]
		}
		apply(cmd, key, val)
	}

	// Ensure we are at the end of the file for subsequent writes
	_, err := w.file.Seek(0, 2)
	return err
}

// Close closes the WAL file.
func (w *WAL) Close() error {
	return w.file.Close()
}
