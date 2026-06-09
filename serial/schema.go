package serial

// MachineSchema is the JSON-serializable representation of a Machine definition.
type MachineSchema struct {
	ID          string             `json:"id"`
	States      []StateSchema      `json:"states"`
	Transitions []TransitionSchema `json:"transitions"`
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
