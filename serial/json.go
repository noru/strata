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
	return schema
}

func fromSchema(schema MachineSchema) (*fsm.Machine, error) {
	b := fsm.NewBuilder(schema.ID)
	for _, s := range schema.States {
		var opts []fsm.StateOption
		if s.IsInitial {
			opts = append(opts, fsm.AsInitial())
		}
		if s.IsFinal {
			opts = append(opts, fsm.AsFinal())
		}
		b.State(s.ID, opts...)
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
	return m, nil
}
