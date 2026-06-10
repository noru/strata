package dsl_test

import (
	"strings"
	"testing"
	fsm "github.com/noru/strata"
	"github.com/noru/strata/dsl"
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

func TestCompactColonFormat(t *testing.T) {
	input := `stateDiagram-v2
    [*] --> a
    a --> b: go
    b --> c: done
    c --> [*]`
	m, err := dsl.FromMermaid(input)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	_ = m.Start()
	if err := m.Send(fsm.Event{Name: "go"}); err != nil {
		t.Fatalf("send go: %v", err)
	}
	if m.Current() != "b" {
		t.Errorf("current = %q, want b", m.Current())
	}
}

func TestEventlessTransition(t *testing.T) {
	// Eventless transitions use destination state ID as event name.
	input := `stateDiagram-v2
    [*] --> a
    a --> b
    b --> c: done
    c --> [*]`
	m, err := dsl.FromMermaid(input)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	_ = m.Start()
	if err := m.Send(fsm.Event{Name: "b"}); err != nil {
		t.Fatalf("send b: %v", err)
	}
	if m.Current() != "b" {
		t.Errorf("current = %q, want b", m.Current())
	}
}

func TestNoteBlockSkipped(t *testing.T) {
	input := `stateDiagram-v2
    note left of [*]
        some annotation text
    end note
    [*] --> idle
    idle --> running: start
    running --> [*]`
	m, err := dsl.FromMermaid(input)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	_ = m.Start()
	if m.Current() != "idle" {
		t.Errorf("current = %q, want idle", m.Current())
	}
}

func TestCompositeStateAsSubMachine(t *testing.T) {
	// Composite state PROC has sub-machine with states pending→done.
	// Outer machine: init → PROC → finish.
	// Exiting PROC via event "ok" (defined on the outer transition).
	input := `stateDiagram-v2
    state PROC {
        [*] --> pending
        pending --> done: complete
        done --> [*]
    }
    [*] --> init
    init --> PROC: start
    PROC --> finish: ok
    finish --> [*]`
	m, err := dsl.FromMermaidAs(input, "test")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	_ = m.Start()
	if m.Current() != "init" {
		t.Errorf("initial state = %q, want init", m.Current())
	}
	_ = m.Send(fsm.Event{Name: "start"})
	if m.Current() != "PROC" {
		t.Fatalf("after start: current = %q, want PROC", m.Current())
	}
	if m.SubMachine() == nil {
		t.Fatal("PROC state should have a sub-machine")
	}
	if m.SubMachine().Current() != "pending" {
		t.Errorf("sub initial = %q, want pending", m.SubMachine().Current())
	}
	_ = m.SendToSub(fsm.Event{Name: "complete"})
	if m.SubMachine().Current() != "done" {
		t.Errorf("sub after complete = %q, want done", m.SubMachine().Current())
	}
	_ = m.Send(fsm.Event{Name: "ok"})
	if m.Current() != "finish" {
		t.Errorf("after ok: current = %q, want finish", m.Current())
	}
	if !m.IsFinished() {
		t.Error("expected machine to be finished")
	}
}

func TestStateAliasIgnored(t *testing.T) {
	// Aliases like "STATE: display label" should register the state but not fail.
	input := `stateDiagram-v2
    DONE: Done State
    [*] --> idle
    idle --> DONE: finish
    DONE --> [*]`
	m, err := dsl.FromMermaid(input)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	_ = m.Start()
	_ = m.Send(fsm.Event{Name: "finish"})
	if m.Current() != "DONE" {
		t.Errorf("current = %q, want DONE", m.Current())
	}
	if !m.IsFinished() {
		t.Error("DONE should be final")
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

func TestDeepNestedCompositeState(t *testing.T) {
	// OUTER contains INNER — exercises collectBlock depth++ and inner-} append paths.
	input := `stateDiagram-v2
    state OUTER {
        state INNER {
            [*] --> x
        }
        [*] --> INNER
    }
    [*] --> OUTER`
	m, err := dsl.FromMermaidAs(input, "deep")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	_ = m.Start()
	if m.Current() != "OUTER" {
		t.Errorf("current = %q, want OUTER", m.Current())
	}
	if m.SubMachine() == nil {
		t.Fatal("OUTER should have a sub-machine")
	}
	if m.SubMachine().Current() != "INNER" {
		t.Errorf("sub current = %q, want INNER", m.SubMachine().Current())
	}
}
