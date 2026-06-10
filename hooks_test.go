package fsm_test

import (
	"errors"
	"testing"
	fsm "github.com/noru/strata"
)

func TestBeforeTransitionCanBlock(t *testing.T) {
	m := fsm.New("hook-block")
	m.AddState(&fsm.State{ID: "a", IsInitial: true})
	m.AddState(&fsm.State{ID: "b"})
	m.AddTransition(&fsm.Transition{From: "a", To: "b", Event: "go"})
	m.SetHooks(&fsm.Hooks{
		BeforeTransition: func(ctx *fsm.Context) error {
			return errors.New("blocked")
		},
	})
	_ = m.Start()
	err := m.Send(fsm.Event{Name: "go"})
	if err == nil || err.Error() != "blocked" {
		t.Errorf("expected blocked error, got %v", err)
	}
	if m.Current() != "a" {
		t.Errorf("state should still be a, got %q", m.Current())
	}
}

func TestAfterTransitionCalled(t *testing.T) {
	called := false
	m := fsm.New("hook-after")
	m.AddState(&fsm.State{ID: "a", IsInitial: true})
	m.AddState(&fsm.State{ID: "b"})
	m.AddTransition(&fsm.Transition{From: "a", To: "b", Event: "go"})
	m.SetHooks(&fsm.Hooks{
		AfterTransition: func(ctx *fsm.Context) { called = true },
	})
	_ = m.Start()
	_ = m.Send(fsm.Event{Name: "go"})
	if !called {
		t.Error("AfterTransition hook was not called")
	}
}

func TestOnFinalStateCalled(t *testing.T) {
	called := false
	m := fsm.New("hook-final")
	m.AddState(&fsm.State{ID: "a", IsInitial: true})
	m.AddState(&fsm.State{ID: "b", IsFinal: true})
	m.AddTransition(&fsm.Transition{From: "a", To: "b", Event: "go"})
	m.SetHooks(&fsm.Hooks{
		OnFinalState: func(state *fsm.State, ctx *fsm.Context) { called = true },
	})
	_ = m.Start()
	_ = m.Send(fsm.Event{Name: "go"})
	if !called {
		t.Error("OnFinalState hook was not called")
	}
}
