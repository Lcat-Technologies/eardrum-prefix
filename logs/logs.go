package logs

import (
	"sync"

	interfaces "github.com/Lcat-Technologies/eardrum-interfaces/log"
)

// Store holds log entries safely in memory across goroutines.
type Store struct {
	mu      sync.Mutex            // Protects concurrent access to entries.
	entries []interfaces.LogEntry // In-memory queue of pending log entries.
}

// Global is the shared in-memory log buffer accessed across packages.
var Global = &Store{
	entries: make([]interfaces.LogEntry, 0, 100),
}

// Add appends a single non-nil log entry to the in-memory store.
func (s *Store) Add(entry interfaces.LogEntry) {
	if entry == nil {
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.entries = append(s.entries, entry)
}

// TakeBatch removes up to limit entries from the front of the slice,
// returns that batch, and leaves only the remaining entries in memory.
func (s *Store) TakeBatch(limit int) []interfaces.LogEntry {
	if limit <= 0 {
		return nil
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if len(s.entries) == 0 {
		return nil
	}

	// Determine how many items to pull in this batch.
	n := limit
	if len(s.entries) < n {
		n = len(s.entries)
	}

	// Copy the batch into a new slice so the caller owns its backing array.
	batch := make([]interfaces.LogEntry, n)
	copy(batch, s.entries[:n])

	// Shift remaining entries to the front and shrink the slice length.
	remaining := len(s.entries) - n
	copy(s.entries[:remaining], s.entries[n:])
	s.entries = s.entries[:remaining]

	return batch
}

// Count returns the current number of buffered log entries in memory.
func (s *Store) Count() int {
	s.mu.Lock()
	defer s.mu.Unlock()

	return len(s.entries)
}
