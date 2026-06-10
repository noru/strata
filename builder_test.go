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
