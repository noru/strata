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

func TestSubMachineResetOnExit(t *testing.T) {
	// sub-machine should reset to initial state each time the composite state is re-entered.
	sub := fsm.New("sub")
	sub.AddState(&fsm.State{ID: "s1", IsInitial: true})
	sub.AddState(&fsm.State{ID: "s2"})
	sub.AddTransition(&fsm.Transition{From: "s1", To: "s2", Event: "advance"})

	parent := fsm.New("parent")
	parent.AddState(&fsm.State{ID: "idle", IsInitial: true})
	parent.AddState(&fsm.State{ID: "active", SubMachine: sub})
	parent.AddTransition(&fsm.Transition{From: "idle", To: "active", Event: "enter"})
	parent.AddTransition(&fsm.Transition{From: "active", To: "idle", Event: "exit"})

	_ = parent.Start()

	// First entry: advance sub-machine to s2.
	_ = parent.Send(fsm.Event{Name: "enter"})
	_ = parent.SendToSub(fsm.Event{Name: "advance"})
	if parent.SubMachine().Current() != "s2" {
		t.Fatalf("first entry: sub current = %q, want s2", parent.SubMachine().Current())
	}
	if parent.SubMachine().Activations() != 1 {
		t.Errorf("activations after first entry = %d, want 1", parent.SubMachine().Activations())
	}

	// Exit: sub-machine should reset.
	_ = parent.Send(fsm.Event{Name: "exit"})
	if parent.SubMachine() != nil {
		t.Error("sub-machine should not be visible outside composite state")
	}

	// Second entry: sub-machine must restart from s1.
	_ = parent.Send(fsm.Event{Name: "enter"})
	if parent.SubMachine().Current() != "s1" {
		t.Errorf("second entry: sub current = %q, want s1", parent.SubMachine().Current())
	}
	if parent.SubMachine().Activations() != 2 {
		t.Errorf("activations after second entry = %d, want 2", parent.SubMachine().Activations())
	}
}

func TestActivationsOuterMachine(t *testing.T) {
	m := fsm.New("m")
	m.AddState(&fsm.State{ID: "a", IsInitial: true})
	if m.Activations() != 0 {
		t.Errorf("before Start: activations = %d, want 0", m.Activations())
	}
	_ = m.Start()
	if m.Activations() != 1 {
		t.Errorf("after Start: activations = %d, want 1", m.Activations())
	}
	// Calling Start again must not increment.
	_ = m.Start()
	if m.Activations() != 1 {
		t.Errorf("after double Start: activations = %d, want 1", m.Activations())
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
