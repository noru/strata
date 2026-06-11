package serial

import (
	"encoding/json"

	fsm "github.com/noru/strata"
)

// Marshal serializes a Machine definition to JSON.
func Marshal(m *fsm.Machine) ([]byte, error) {
	return json.Marshal(toSchema(m))
}

// MarshalIndent is like Marshal but with indented output.
func MarshalIndent(m *fsm.Machine) ([]byte, error) {
	return json.MarshalIndent(toSchema(m), "", "  ")
}

// Unmarshal deserializes JSON into a new Machine. The machine is not started.
func Unmarshal(data []byte) (*fsm.Machine, error) {
	var schema MachineSchema
	if err := json.Unmarshal(data, &schema); err != nil {
		return nil, err
	}
	return fromSchema(schema)
}

func toSchema(m *fsm.Machine) MachineSchema {
	schema := MachineSchema{
		ID:           m.ID(),
		CurrentState: m.Current(),
		PrevState:    m.Previous(),
	}
	for _, s := range m.States() {
		schema.States = append(schema.States, StateSchema{
			ID:        s.ID,
			IsInitial: s.IsInitial,
			IsFinal:   s.IsFinal,
		})
	}
	for _, t := range m.Transitions() {
		schema.Transitions = append(schema.Transitions, TransitionSchema{
			From:  t.From,
			To:    t.To,
			Event: t.Event,
		})
	}
	if h := m.History(); h != nil {
		entries := h.Entries()
		schema.HistoryMaxSize = h.MaxSize()
		schema.History = make([]HistoryEntrySchema, len(entries))
		for i, e := range entries {
			errStr := ""
			if e.Err != nil {
				errStr = e.Err.Error()
			}
			schema.History[i] = HistoryEntrySchema{
				Timestamp: e.Timestamp,
				MachineID: e.MachineID,
				From:      e.From,
				To:        e.To,
				Event:     e.Event,
				Payload:   e.Payload,
				Err:       errStr,
			}
		}
	}
	return schema
}

func fromSchema(schema MachineSchema) (*fsm.Machine, error) {
	var opts []fsm.Option
	if schema.HistoryMaxSize > 0 {
		opts = append(opts, fsm.WithHistorySize(schema.HistoryMaxSize))
	}
	b := fsm.NewBuilder(schema.ID, opts...)
	for _, s := range schema.States {
		var sopts []fsm.StateOption
		if s.IsInitial {
			sopts = append(sopts, fsm.AsInitial())
		}
		if s.IsFinal {
			sopts = append(sopts, fsm.AsFinal())
		}
		b.State(s.ID, sopts...)
	}
	for _, t := range schema.Transitions {
		b.Transition(t.From, t.To, t.Event)
	}
	m, err := b.Build()
	if err != nil {
		return nil, err
	}
	if schema.CurrentState != "" {
		if err := m.StartAt(schema.CurrentState, schema.PrevState); err != nil {
			return nil, err
		}
	}
	if h := m.History(); h != nil && len(schema.History) > 0 {
		entries := make([]fsm.HistoryEntry, len(schema.History))
		for i, e := range schema.History {
			entries[i] = fsm.HistoryEntry{
				Timestamp: e.Timestamp,
				MachineID: e.MachineID,
				From:      e.From,
				To:        e.To,
				Event:     e.Event,
				Payload:   e.Payload,
			}
		}
		h.Inject(entries)
	}
	return m, nil
}
