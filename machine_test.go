package fsm_test

import (
	"testing"

	fsm "github.com/dxiu/strata"
)

func buildSimpleMachine() *fsm.Machine {
	m := fsm.New("simple")
	m.AddState(&fsm.State{ID: "idle", IsInitial: true})
	m.AddState(&fsm.State{ID: "running"})
	m.AddState(&fsm.State{ID: "done", IsFinal: true})
	m.AddTransition(&fsm.Transition{From: "idle", To: "running", Event: "start"})
	m.AddTransition(&fsm.Transition{From: "running", To: "done", Event: "finish"})
	return m
}

func TestMachineStart(t *testing.T) {
	m := buildSimpleMachine()
	if err := m.Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if m.Current() != "idle" {
		t.Errorf("current = %q, want %q", m.Current(), "idle")
	}
}

func TestMachineSend(t *testing.T) {
	m := buildSimpleMachine()
	_ = m.Start()
	if err := m.Send(fsm.Event{Name: "start"}); err != nil {
		t.Fatalf("Send start: %v", err)
	}
	if m.Current() != "running" {
		t.Errorf("current = %q, want %q", m.Current(), "running")
	}
}

func TestMachineFinalState(t *testing.T) {
	m := buildSimpleMachine()
	_ = m.Start()
	_ = m.Send(fsm.Event{Name: "start"})
	_ = m.Send(fsm.Event{Name: "finish"})
	if !m.IsFinished() {
		t.Error("expected machine to be finished")
	}
	err := m.Send(fsm.Event{Name: "start"})
	if err != fsm.ErrInFinalState {
		t.Errorf("expected ErrInFinalState, got %v", err)
	}
}

func TestMachineUnknownEvent(t *testing.T) {
	m := buildSimpleMachine()
	_ = m.Start()
	err := m.Send(fsm.Event{Name: "unknown"})
	if err != fsm.ErrTransitionNotFound {
		t.Errorf("expected ErrTransitionNotFound, got %v", err)
	}
}

func TestMachineDoubleStart(t *testing.T) {
	m := buildSimpleMachine()
	_ = m.Start()
	err := m.Start()
	if err != fsm.ErrAlreadyStarted {
		t.Errorf("expected ErrAlreadyStarted, got %v", err)
	}
}
