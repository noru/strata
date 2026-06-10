package fsm_test

import (
	"testing"
	fsm "github.com/noru/strata"
)

func TestBuilderBasic(t *testing.T) {
	m, err := fsm.NewBuilder("traffic").
		State("red", fsm.AsInitial()).
		State("green").
		State("yellow").
		Transition("red", "green", "go").
		Transition("green", "yellow", "slow").
		Transition("yellow", "red", "stop").
		Build()
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	_ = m.Start()
	if m.Current() != "red" {
		t.Errorf("current = %q, want red", m.Current())
	}
	_ = m.Send(fsm.Event{Name: "go"})
	if m.Current() != "green" {
		t.Errorf("current = %q, want green", m.Current())
	}
}

func TestTransitionWithActions(t *testing.T) {
	called := false
	m, err := fsm.NewBuilder("with-actions").
		State("a", fsm.AsInitial()).
		State("b").
		TransitionWithActions("a", "b", "go",
			[]fsm.Action{func(ctx *fsm.Context) error { called = true; return nil }},
		).
		Build()
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	_ = m.Start()
	_ = m.Send(fsm.Event{Name: "go"})
	if !called {
		t.Error("transition action was not called")
	}
	if m.Current() != "b" {
		t.Errorf("current = %q, want b", m.Current())
	}
}

func TestTransitionWithActionsAndGuard(t *testing.T) {
	m, err := fsm.NewBuilder("guarded-action").
		State("a", fsm.AsInitial()).
		State("b").
		TransitionWithActions("a", "b", "go",
			[]fsm.Action{func(ctx *fsm.Context) error { return nil }},
			func(ctx *fsm.Context) bool { return false },
		).
		Build()
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	_ = m.Start()
	err = m.Send(fsm.Event{Name: "go"})
	if err != fsm.ErrGuardRejected {
		t.Errorf("expected ErrGuardRejected, got %v", err)
	}
}

func TestBuilderDuplicateStateFails(t *testing.T) {
	_, err := fsm.NewBuilder("dup").
		State("a", fsm.AsInitial()).
		State("a").
		Build()
	if err == nil {
		t.Error("expected error for duplicate state, got nil")
	}
}

func TestBuilderWithHooks(t *testing.T) {
	entered := ""
	m, err := fsm.NewBuilder("hook-builder").
		State("a", fsm.AsInitial()).
		State("b").
		Transition("a", "b", "go").
		WithHooks(&fsm.Hooks{
			OnEnterState: func(s *fsm.State, ctx *fsm.Context) { entered = s.ID },
		}).
		Build()
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	_ = m.Start()
	_ = m.Send(fsm.Event{Name: "go"})
	if entered != "b" {
		t.Errorf("entered = %q, want b", entered)
	}
}
