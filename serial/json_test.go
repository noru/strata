package serial_test

import (
	"encoding/json"
	"testing"

	fsm "github.com/dxiu/strata"
	"github.com/dxiu/strata/serial"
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
