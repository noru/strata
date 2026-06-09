package fsm_test

import (
	"testing"
	fsm "github.com/dxiu/strata"
)

func TestEventName(t *testing.T) {
	e := fsm.Event{Name: "start", Payload: 42}
	if e.Name != "start" {
		t.Errorf("got %q, want %q", e.Name, "start")
	}
}

func TestStateID(t *testing.T) {
	s := &fsm.State{ID: "idle", IsInitial: true}
	if s.ID != "idle" {
		t.Errorf("got %q, want %q", s.ID, "idle")
	}
	if !s.IsInitial {
		t.Error("expected IsInitial=true")
	}
}

func TestContextData(t *testing.T) {
	ctx := &fsm.Context{Data: map[string]any{"key": "value"}}
	if ctx.Data["key"] != "value" {
		t.Errorf("got %v, want %q", ctx.Data["key"], "value")
	}
}
