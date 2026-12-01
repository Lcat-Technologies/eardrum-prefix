package logs

import (
	"fmt"
	"sync"
	"time"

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
	fmt.Println("adding entry")
	s.entries = append(s.entries, entry)
	fmt.Println("added entry")
	//s.PrintAllKeep()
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

// NewEntry builds a LogEntry from explicit fields in interface declaration order
// and appends it to the Global log store.
type entry struct {
	path        string
	message     string
	identifier  string
	role        string
	level       string
	code        string
	status      string
	loggingTime time.Time
}

// Path returns the request path, route, or resource location associated with the log entry.
func (e entry) Path() string { return e.path }

// Message returns the human-readable log message describing the event.
func (e entry) Message() string { return e.message }

// Identifier returns the entity or trace identifier (such as a phone number or username).
func (e entry) Identifier() string { return e.identifier }

// Role returns the role of the actor or user associated with the log event.
func (e entry) Role() string { return e.role }

// Level returns the severity level string of the log entry (for example, "INFO", "WARN", or "ERROR").
func (e entry) Level() string { return e.level }

// Code returns the application or error code categorizing the event.
func (e entry) Code() string { return e.code }

// Status returns the outcome or processing status of the operation.
func (e entry) Status() string { return e.status }

// LoggingTime returns the timestamp when the log event was recorded.
func (e entry) LoggingTime() time.Time { return e.loggingTime }

// NewEntry constructs and returns a LogEntry from explicit fields in interface declaration order, and adds it to global logs store.
func NewEntry(
	path string,
	message string,
	identifier string,
	role string,
	level string,
	code string,
	status string,
	loggingTime time.Time,
) {
	e := entry{
		path:        path,
		message:     message,
		identifier:  identifier,
		role:        role,
		level:       level,
		code:        code,
		status:      status,
		loggingTime: loggingTime,
	}

	Global.Add(e)
}

// PrintAllKeep prints every entry currently in the store without removing them.
func (s *Store) PrintAllKeep() {
	s.mu.Lock()
	snapshot := make([]interfaces.LogEntry, len(s.entries))
	copy(snapshot, s.entries)
	s.mu.Unlock()

	for _, e := range snapshot {
		if e == nil {
			continue
		}
		fmt.Printf(
			"[%s] level=%s status=%s code=%s path=%s role=%s id=%s msg=%q\n",
			e.LoggingTime().Format(time.RFC3339),
			e.Level(),
			e.Status(),
			e.Code(),
			e.Path(),
			e.Role(),
			e.Identifier(),
			e.Message(),
		)
	}
}
