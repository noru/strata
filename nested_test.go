package fsm_test

import (
	"testing"

	fsm "github.com/noru/strata"
)

func buildNestedMachine() *fsm.Machine {
	sub := fsm.New("sub")
	sub.AddState(&fsm.State{ID: "init", IsInitial: true})
	sub.AddState(&fsm.State{ID: "processing"})
	sub.AddState(&fsm.State{ID: "complete", IsFinal: true})
	sub.AddTransition(&fsm.Transition{From: "init", To: "processing", Event: "process"})
	sub.AddTransition(&fsm.Transition{From: "processing", To: "complete", Event: "done"})

	parent := fsm.New("parent")
	parent.AddState(&fsm.State{ID: "idle", IsInitial: true})
	parent.AddState(&fsm.State{
		ID:         "active",
		SubMachine: sub,
	})
	parent.AddState(&fsm.State{ID: "finished", IsFinal: true})
	parent.AddTransition(&fsm.Transition{From: "idle", To: "active", Event: "activate"})
	parent.AddTransition(&fsm.Transition{From: "active", To: "finished", Event: "sub_complete"})
	return parent
}

func TestNestedMachineStart(t *testing.T) {
	parent := buildNestedMachine()
	_ = parent.Start()
	_ = parent.Send(fsm.Event{Name: "activate"})

	sub := parent.SubMachine()
	if sub == nil {
		t.Fatal("expected active sub-machine, got nil")
	}
	if sub.Current() != "init" {
		t.Errorf("sub current = %q, want %q", sub.Current(), "init")
	}
}

func TestNestedEventForwarding(t *testing.T) {
	parent := buildNestedMachine()
	_ = parent.Start()
	_ = parent.Send(fsm.Event{Name: "activate"})

	_ = parent.SendToSub(fsm.Event{Name: "process"})
	sub := parent.SubMachine()
	if sub.Current() != "processing" {
		t.Errorf("sub current = %q, want processing", sub.Current())
	}
}

func TestSendToSubNoSubMachine(t *testing.T) {
	m := fsm.New("no-sub")
	m.AddState(&fsm.State{ID: "idle", IsInitial: true})
	_ = m.Start()
	err := m.SendToSub(fsm.Event{Name: "anything"})
	if err != fsm.ErrStateNotFound {
		t.Errorf("expected ErrStateNotFound, got %v", err)
	}
}

func TestSubMachineBeforeStart(t *testing.T) {
	sub := fsm.New("sub")
	sub.AddState(&fsm.State{ID: "s", IsInitial: true})
	m := fsm.New("parent")
	m.AddState(&fsm.State{ID: "a", IsInitial: true, SubMachine: sub})
	// before Start, current="" which is not in states map → SubMachine returns nil
	if m.SubMachine() != nil {
		t.Error("expected nil SubMachine before Start")
	}
}

func TestNestedSubMachineCompletion(t *testing.T) {
	parent := buildNestedMachine()
	_ = parent.Start()
	_ = parent.Send(fsm.Event{Name: "activate"})
	_ = parent.SendToSub(fsm.Event{Name: "process"})
	_ = parent.SendToSub(fsm.Event{Name: "done"})

	if parent.Current() != "finished" {
		t.Errorf("parent current = %q, want finished", parent.Current())
	}
}
