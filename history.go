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

// EventSequence returns the ordered list of event names for playback.
func (h *History) EventSequence() []string {
	out := make([]string, len(h.entries))
	for i, e := range h.entries {
		out[i] = e.Event
	}
	return out
}
