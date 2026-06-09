package dsl_test

import (
	"strings"
	"testing"
	fsm "github.com/dxiu/strata"
	"github.com/dxiu/strata/dsl"
)

func buildTrafficLight() *fsm.Machine {
	m, _ := fsm.NewBuilder("traffic").
		State("red", fsm.AsInitial()).
		State("green").
		State("yellow").
		Transition("red", "green", "go").
		Transition("green", "yellow", "slow").
		Transition("yellow", "red", "stop").
		Build()
	return m
}

func TestMermaidExport(t *testing.T) {
	m := buildTrafficLight()
	out := dsl.ToMermaid(m)
	if !strings.Contains(out, "stateDiagram-v2") {
		t.Error("missing stateDiagram-v2 header")
	}
	if !strings.Contains(out, "[*] --> red") {
		t.Error("missing initial state marker")
	}
	if !strings.Contains(out, "red --> green : go") {
		t.Error("missing red->green transition")
	}
}

func TestMermaidRoundTrip(t *testing.T) {
	original := buildTrafficLight()
	mermaidStr := dsl.ToMermaid(original)

	restored, err := dsl.FromMermaid(mermaidStr)
	if err != nil {
		t.Fatalf("FromMermaid: %v", err)
	}
	_ = restored.Start()
	if restored.Current() != "red" {
		t.Errorf("current = %q, want red", restored.Current())
	}
	_ = restored.Send(fsm.Event{Name: "go"})
	if restored.Current() != "green" {
		t.Errorf("current = %q, want green", restored.Current())
	}
}

func TestMermaidFinalState(t *testing.T) {
	m, _ := fsm.NewBuilder("simple").
		State("a", fsm.AsInitial()).
		State("b", fsm.AsFinal()).
		Transition("a", "b", "go").
		Build()
	out := dsl.ToMermaid(m)
	if !strings.Contains(out, "b --> [*]") {
		t.Errorf("missing final state marker, got:\n%s", out)
	}
}
