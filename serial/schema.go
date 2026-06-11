package serial

import "time"

// MachineSchema is the JSON-serializable representation of a Machine definition.
// CurrentState and PrevState are optional: when present, Unmarshal restores the
// machine to that position via StartAt instead of calling Start.
type MachineSchema struct {
	ID             string               `json:"id"`
	States         []StateSchema        `json:"states"`
	Transitions    []TransitionSchema   `json:"transitions"`
	CurrentState   string               `json:"currentState,omitempty"`
	PrevState      string               `json:"prevState,omitempty"`
	HistoryMaxSize int                  `json:"historyMaxSize,omitempty"`
	History        []HistoryEntrySchema `json:"history,omitempty"`
}

// StateSchema represents a single state for serialization.
type StateSchema struct {
	ID        string `json:"id"`
	IsInitial bool   `json:"isInitial,omitempty"`
	IsFinal   bool   `json:"isFinal,omitempty"`
}

// TransitionSchema represents a single transition for serialization.
type TransitionSchema struct {
	From  string `json:"from"`
	To    string `json:"to"`
	Event string `json:"event"`
}

// HistoryEntrySchema is the serializable form of a history entry.
// Err is stored as a string so it survives JSON round-trips.
type HistoryEntrySchema struct {
	Timestamp time.Time `json:"timestamp"`
	MachineID string    `json:"machineId"`
	From      string    `json:"from"`
	To        string    `json:"to"`
	Event     string    `json:"event"`
	Payload   any       `json:"payload,omitempty"`
	Err       string    `json:"err,omitempty"`
}
