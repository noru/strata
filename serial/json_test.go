package serial_test

import (
	"encoding/json"
	"strings"
	"testing"

	fsm "github.com/noru/strata"
	"github.com/noru/strata/serial"
)

func TestMarshalUnmarshal(t *testing.T) {
	m, _ := fsm.NewBuilder("order").
		State("pending", fsm.AsInitial()).
		State("processing").
		State("shipped", fsm.AsFinal()).
		Transition("pending", "processing", "confirm").
		Transition("processing", "shipped", "ship").
		Build()

	data, err := serial.Marshal(m)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	m2, err := serial.Unmarshal(data)
	if err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	_ = m2.Start()
	if m2.Current() != "pending" {
		t.Errorf("current = %q, want pending", m2.Current())
	}
	_ = m2.Send(fsm.Event{Name: "confirm"})
	if m2.Current() != "processing" {
		t.Errorf("current = %q, want processing", m2.Current())
	}
}

func TestMarshalIndent(t *testing.T) {
	m, _ := fsm.NewBuilder("indent").
		State("a", fsm.AsInitial()).
		State("b", fsm.AsFinal()).
		Transition("a", "b", "go").
		Build()
	data, err := serial.MarshalIndent(m)
	if err != nil {
		t.Fatalf("MarshalIndent: %v", err)
	}
	// indented output must contain newlines
	if !strings.Contains(string(data), "\n") {
		t.Error("expected indented JSON with newlines")
	}
	// must still be parseable
	m2, err := serial.Unmarshal(data)
	if err != nil {
		t.Fatalf("Unmarshal of indented JSON: %v", err)
	}
	_ = m2.Start()
	if m2.Current() != "a" {
		t.Errorf("current = %q, want a", m2.Current())
	}
}

func TestUnmarshalInvalidJSON(t *testing.T) {
	_, err := serial.Unmarshal([]byte(`not json`))
	if err == nil {
		t.Error("expected error for invalid JSON, got nil")
	}
}

func TestMarshalRestoresState(t *testing.T) {
	m, _ := fsm.NewBuilder("order").
		State("pending", fsm.AsInitial()).
		State("processing").
		State("shipped", fsm.AsFinal()).
		Transition("pending", "processing", "confirm").
		Transition("processing", "shipped", "ship").
		Build()
	_ = m.Start()
	_ = m.Send(fsm.Event{Name: "confirm"}) // now in "processing", previous = "pending"

	data, err := serial.Marshal(m)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	m2, err := serial.Unmarshal(data)
	if err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if m2.Current() != "processing" {
		t.Errorf("current = %q, want processing", m2.Current())
	}
	if m2.Previous() != "pending" {
		t.Errorf("previous = %q, want pending", m2.Previous())
	}
	// must be able to continue from restored state
	if err := m2.Send(fsm.Event{Name: "ship"}); err != nil {
		t.Fatalf("Send after restore: %v", err)
	}
	if m2.Current() != "shipped" {
		t.Errorf("current after ship = %q, want shipped", m2.Current())
	}
}

func TestMarshalUnstartedMachineHasNoCurrentState(t *testing.T) {
	m, _ := fsm.NewBuilder("order").
		State("pending", fsm.AsInitial()).
		State("done", fsm.AsFinal()).
		Transition("pending", "done", "finish").
		Build()
	// do NOT start — Current() returns ""

	data, _ := serial.Marshal(m)
	var raw map[string]any
	_ = json.Unmarshal(data, &raw)
	if _, ok := raw["currentState"]; ok {
		t.Error("expected currentState to be omitted for unstarted machine")
	}

	// Unmarshal should return an unstarted machine (no StartAt called)
	m2, err := serial.Unmarshal(data)
	if err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if m2.Current() != "" {
		t.Errorf("current = %q, want empty for unstarted machine", m2.Current())
	}
	// calling Start() must still work
	if err := m2.Start(); err != nil {
		t.Fatalf("Start after unmarshal of unstarted machine: %v", err)
	}
}

func TestSchemaIsValidJSON(t *testing.T) {
	m, _ := fsm.NewBuilder("test").
		State("a", fsm.AsInitial()).
		State("b", fsm.AsFinal()).
		Transition("a", "b", "go").
		Build()
	data, _ := serial.Marshal(m)
	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Errorf("not valid JSON: %v", err)
	}
	if raw["id"] != "test" {
		t.Errorf("id = %v, want test", raw["id"])
	}
}
