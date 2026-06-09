package fsm_test

import (
	"testing"
	fsm "github.com/dxiu/strata"
)

func TestGuardBlocksTransition(t *testing.T) {
	m := fsm.New("guarded")
	m.AddState(&fsm.State{ID: "idle", IsInitial: true})
	m.AddState(&fsm.State{ID: "running"})
	m.AddTransition(&fsm.Transition{
		From:  "idle",
		To:    "running",
		Event: "start",
		Guards: []fsm.Guard{
			func(ctx *fsm.Context) bool { return false },
		},
	})
	_ = m.Start()
	err := m.Send(fsm.Event{Name: "start"})
	if err != fsm.ErrGuardRejected {
		t.Errorf("expected ErrGuardRejected, got %v", err)
	}
	if m.Current() != "idle" {
		t.Errorf("current should still be idle, got %q", m.Current())
	}
}

func TestActionExecutedOnTransition(t *testing.T) {
	called := false
	m := fsm.New("action")
	m.AddState(&fsm.State{ID: "a", IsInitial: true})
	m.AddState(&fsm.State{ID: "b"})
	m.AddTransition(&fsm.Transition{
		From:  "a",
		To:    "b",
		Event: "go",
		Actions: []fsm.Action{
			func(ctx *fsm.Context) error { called = true; return nil },
		},
	})
	_ = m.Start()
	_ = m.Send(fsm.Event{Name: "go"})
	if !called {
		t.Error("action was not called")
	}
}

func TestEntryExitActions(t *testing.T) {
	var log []string
	m := fsm.New("entry-exit")
	m.AddState(&fsm.State{
		ID:        "a",
		IsInitial: true,
		OnExit:    []fsm.Action{func(ctx *fsm.Context) error { log = append(log, "exit-a"); return nil }},
	})
	m.AddState(&fsm.State{
		ID:      "b",
		OnEnter: []fsm.Action{func(ctx *fsm.Context) error { log = append(log, "enter-b"); return nil }},
	})
	m.AddTransition(&fsm.Transition{From: "a", To: "b", Event: "go"})
	_ = m.Start()
	_ = m.Send(fsm.Event{Name: "go"})
	if len(log) != 2 || log[0] != "exit-a" || log[1] != "enter-b" {
		t.Errorf("unexpected log: %v", log)
	}
}
