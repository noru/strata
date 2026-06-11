package fsm

import "time"

// HistoryEntry records a single transition.
type HistoryEntry struct {
	Timestamp time.Time
	MachineID string
	From      string
	To        string
	Event     string
	Payload   any
	Err       error
}

// History stores ordered transition records.
type History struct {
	entries []HistoryEntry
	maxSize int
}

func newHistory(maxSize int) *History { return &History{maxSize: maxSize} }

// MaxSize returns the maximum number of entries this history can hold.
func (h *History) MaxSize() int { return h.maxSize }

func (h *History) record(machineID, from, to, event string, payload any, err error) {
	if len(h.entries) >= h.maxSize {
		h.entries = h.entries[1:]
	}
	h.entries = append(h.entries, HistoryEntry{
		Timestamp: time.Now(),
		MachineID: machineID,
		From:      from,
		To:        to,
		Event:     event,
		Payload:   payload,
		Err:       err,
	})
}

// Entries returns a snapshot of history entries.
func (h *History) Entries() []HistoryEntry {
	out := make([]HistoryEntry, len(h.entries))
	copy(out, h.entries)
	return out
}

// Inject replaces the history buffer with the supplied entries, capped to maxSize.
// Used by the serial package to restore persisted history.
func (h *History) Inject(entries []HistoryEntry) {
	if len(entries) > h.maxSize {
		entries = entries[len(entries)-h.maxSize:]
	}
	h.entries = make([]HistoryEntry, len(entries))
	copy(h.entries, entries)
}

// EventSequence returns the ordered list of event names for playback.
func (h *History) EventSequence() []string {
	out := make([]string, len(h.entries))
	for i, e := range h.entries {
		out[i] = e.Event
	}
	return out
}
