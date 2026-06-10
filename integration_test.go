package fsm_test

import (
	"testing"
	fsm "github.com/noru/strata"
	"github.com/noru/strata/dsl"
	"github.com/noru/strata/serial"
)

func TestTrafficLightCycle(t *testing.T) {
	m, err := fsm.NewBuilder("traffic", fsm.WithHistorySize(20)).
		State("red", fsm.AsInitial()).
		State("green").
		State("yellow").
		Transition("red", "green", "go").
		Transition("green", "yellow", "slow").
		Transition("yellow", "red", "stop").
		Build()
	if err != nil {
		t.Fatal(err)
	}
	_ = m.Start()

	sequence := []struct{ event, want string }{
		{"go", "green"},
		{"slow", "yellow"},
		{"stop", "red"},
		{"go", "green"},
	}
	for _, step := range sequence {
		if err := m.Send(fsm.Event{Name: step.event}); err != nil {
			t.Fatalf("Send %q: %v", step.event, err)
		}
		if m.Current() != step.want {
			t.Errorf("after %q: current=%q want=%q", step.event, m.Current(), step.want)
		}
	}

	hist := m.History().EventSequence()
	if len(hist) != 4 {
		t.Errorf("history len=%d, want 4", len(hist))
	}
}

func TestJSONRoundTrip(t *testing.T) {
	original, _ := fsm.NewBuilder("order").
		State("new", fsm.AsInitial()).
		State("paid").
		State("shipped").
		State("cancelled", fsm.AsFinal()).
		Transition("new", "paid", "pay").
		Transition("paid", "shipped", "ship").
		Transition("new", "cancelled", "cancel").
		Transition("paid", "cancelled", "cancel").
		Build()

	data, _ := serial.Marshal(original)
	restored, err := serial.Unmarshal(data)
	if err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	_ = restored.Start()
	_ = restored.Send(fsm.Event{Name: "pay"})
	_ = restored.Send(fsm.Event{Name: "cancel"})
	if !restored.IsFinished() {
		t.Errorf("restored machine should be in final state, got %q", restored.Current())
	}
}

func TestMermaidRoundTripIntegration(t *testing.T) {
	original, _ := fsm.NewBuilder("door").
		State("locked", fsm.AsInitial()).
		State("unlocked").
		State("open").
		Transition("locked", "unlocked", "unlock").
		Transition("unlocked", "locked", "lock").
		Transition("unlocked", "open", "open").
		Transition("open", "unlocked", "close").
		Build()

	mermaid := dsl.ToMermaid(original)
	restored, err := dsl.FromMermaid(mermaid)
	if err != nil {
		t.Fatalf("FromMermaid: %v", err)
	}
	_ = restored.Start()
	_ = restored.Send(fsm.Event{Name: "unlock"})
	_ = restored.Send(fsm.Event{Name: "open"})
	if restored.Current() != "open" {
		t.Errorf("current=%q want open", restored.Current())
	}
}

func TestNestedFSMIntegration(t *testing.T) {
	sub, _ := fsm.NewBuilder("payment").
		State("awaiting", fsm.AsInitial()).
		State("processed", fsm.AsFinal()).
		Transition("awaiting", "processed", "paid").
		Build()

	parent, _ := fsm.NewBuilder("checkout").
		State("cart", fsm.AsInitial()).
		State("payment", fsm.WithSubMachine(sub)).
		State("complete", fsm.AsFinal()).
		Transition("cart", "payment", "checkout").
		Transition("payment", "complete", "sub_processed").
		Build()

	_ = parent.Start()
	_ = parent.Send(fsm.Event{Name: "checkout"})
	if parent.Current() != "payment" {
		t.Errorf("parent=%q want payment", parent.Current())
	}
	_ = parent.SendToSub(fsm.Event{Name: "paid"})
	if !parent.IsFinished() {
		t.Errorf("parent should be finished, got %q", parent.Current())
	}
}
