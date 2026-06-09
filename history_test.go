package fsm_test

import (
	"testing"
	fsm "github.com/dxiu/strata"
)

func TestHistoryRecordsTransitions(t *testing.T) {
	m := fsm.New("hist", fsm.WithHistorySize(10))
	m.AddState(&fsm.State{ID: "idle", IsInitial: true})
	m.AddState(&fsm.State{ID: "running"})
	m.AddState(&fsm.State{ID: "done", IsFinal: true})
	m.AddTransition(&fsm.Transition{From: "idle", To: "running", Event: "start"})
	m.AddTransition(&fsm.Transition{From: "running", To: "done", Event: "finish"})
	_ = m.Start()
	_ = m.Send(fsm.Event{Name: "start"})
	_ = m.Send(fsm.Event{Name: "finish"})

	h := m.History()
	if h == nil {
		t.Fatal("expected history, got nil")
	}
	entries := h.Entries()
	if len(entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(entries))
	}
	if entries[0].From != "idle" || entries[0].To != "running" || entries[0].Event != "start" {
		t.Errorf("unexpected first entry: %+v", entries[0])
	}
}

func TestHistoryCappedAtMaxSize(t *testing.T) {
	m := fsm.New("capped", fsm.WithHistorySize(2))
	m.AddState(&fsm.State{ID: "a", IsInitial: true})
	m.AddState(&fsm.State{ID: "b"})
	m.AddTransition(&fsm.Transition{From: "a", To: "b", Event: "go"})
	m.AddTransition(&fsm.Transition{From: "b", To: "a", Event: "back"})
	_ = m.Start()
	_ = m.Send(fsm.Event{Name: "go"})
	_ = m.Send(fsm.Event{Name: "back"})
	_ = m.Send(fsm.Event{Name: "go"})

	entries := m.History().Entries()
	if len(entries) != 2 {
		t.Errorf("expected 2 entries (capped), got %d", len(entries))
	}
}

func TestHistoryPlayback(t *testing.T) {
	m := fsm.New("playback", fsm.WithHistorySize(20))
	m.AddState(&fsm.State{ID: "idle", IsInitial: true})
	m.AddState(&fsm.State{ID: "running"})
	m.AddTransition(&fsm.Transition{From: "idle", To: "running", Event: "start"})
	m.AddTransition(&fsm.Transition{From: "running", To: "idle", Event: "stop"})
	_ = m.Start()
	_ = m.Send(fsm.Event{Name: "start"})
	_ = m.Send(fsm.Event{Name: "stop"})

	events := m.History().EventSequence()
	if len(events) != 2 || events[0] != "start" || events[1] != "stop" {
		t.Errorf("unexpected event sequence: %v", events)
	}
}
