package fsm_test

import (
	"errors"
	"testing"

	fsm "github.com/noru/strata"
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
	if err != fsm.ErrUnknownEvent {
		t.Errorf("expected ErrUnknownEvent, got %v", err)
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

func TestSendUnknownEvent(t *testing.T) {
	m := buildSimpleMachine()
	_ = m.Start()
	err := m.Send(fsm.Event{Name: "nonexistent"})
	if err != fsm.ErrUnknownEvent {
		t.Errorf("expected ErrUnknownEvent, got %v", err)
	}
}

func TestSendKnownEventWrongState(t *testing.T) {
	m := buildSimpleMachine()
	_ = m.Start()
	// "finish" is registered but only valid from "running", not "idle"
	err := m.Send(fsm.Event{Name: "finish"})
	if err != fsm.ErrTransitionNotFound {
		t.Errorf("expected ErrTransitionNotFound, got %v", err)
	}
}

func TestAddStateDuplicate(t *testing.T) {
	m := fsm.New("dup")
	_ = m.AddState(&fsm.State{ID: "a"})
	err := m.AddState(&fsm.State{ID: "a"})
	if err != fsm.ErrDuplicateState {
		t.Errorf("expected ErrDuplicateState, got %v", err)
	}
}

func TestStartNoInitialState(t *testing.T) {
	m := fsm.New("no-initial")
	_ = m.AddState(&fsm.State{ID: "a"})
	err := m.Start()
	if err != fsm.ErrNoInitialState {
		t.Errorf("expected ErrNoInitialState, got %v", err)
	}
}

func TestSendBeforeStart(t *testing.T) {
	m := buildSimpleMachine()
	err := m.Send(fsm.Event{Name: "start"})
	if err != fsm.ErrNotStarted {
		t.Errorf("expected ErrNotStarted, got %v", err)
	}
}

func TestActionErrorTriggersOnError(t *testing.T) {
	var caught error
	m := fsm.New("action-err")
	m.AddState(&fsm.State{ID: "a", IsInitial: true})
	m.AddState(&fsm.State{ID: "b"})
	m.AddTransition(&fsm.Transition{
		From:  "a",
		To:    "b",
		Event: "go",
		Actions: []fsm.Action{
			func(ctx *fsm.Context) error { return errors.New("action failed") },
		},
	})
	m.SetHooks(&fsm.Hooks{
		OnError: func(err error, ctx *fsm.Context) { caught = err },
	})
	_ = m.Start()
	_ = m.Send(fsm.Event{Name: "go"})
	if caught == nil || caught.Error() != "action failed" {
		t.Errorf("expected OnError to receive action error, got %v", caught)
	}
}
