package topology_test

import (
	"testing"

	fsm "github.com/noru/strata"
	"github.com/noru/strata/topology"
)

// ── helpers ───────────────────────────────────────────────────────────────────

func linearMachine() *fsm.Machine {
	m, _ := fsm.NewBuilder("linear").
		State("a", fsm.AsInitial()).
		State("b").
		State("c", fsm.AsFinal()).
		Transition("a", "b", "next").
		Transition("b", "c", "done").
		Build()
	return m
}

func cyclicMachine() *fsm.Machine {
	m, _ := fsm.NewBuilder("cyclic").
		State("red", fsm.AsInitial()).
		State("green").
		State("yellow").
		Transition("red", "green", "go").
		Transition("green", "yellow", "slow").
		Transition("yellow", "red", "stop").
		Build()
	return m
}

// ── Analyze: clean machine ────────────────────────────────────────────────────

func TestAnalyzeCleanMachine(t *testing.T) {
	r := topology.Analyze(linearMachine())
	if r.HasCycles {
		t.Error("unexpected cycle in linear FSM")
	}
	if r.TopologicalOrder == nil {
		t.Error("expected topological order for DAG")
	}
	if len(r.Cycles) != 0 {
		t.Errorf("unexpected cycles: %v", r.Cycles)
	}
	if len(r.UnreachableStates) != 0 {
		t.Errorf("unexpected unreachable: %v", r.UnreachableStates)
	}
	if len(r.TrapStates) != 0 {
		t.Errorf("unexpected traps: %v", r.TrapStates)
	}
	if len(r.ShadowTransitions) != 0 {
		t.Errorf("unexpected shadows: %v", r.ShadowTransitions)
	}
	if len(r.NoExitStates) != 0 {
		t.Errorf("unexpected no-exit: %v", r.NoExitStates)
	}
	if r.Issues() {
		t.Error("clean machine should report no issues")
	}
}

// ── Cycle detection ───────────────────────────────────────────────────────────

func TestCycleDetected(t *testing.T) {
	r := topology.Analyze(cyclicMachine())
	if !r.HasCycles {
		t.Error("expected HasCycles=true")
	}
	if len(r.Cycles) == 0 {
		t.Fatal("expected at least one cycle")
	}
	if r.TopologicalOrder != nil {
		t.Error("expected nil TopologicalOrder when cycles exist")
	}
	// All three states must appear somewhere in the reported cycles.
	inCycle := make(map[string]bool)
	for _, c := range r.Cycles {
		for _, s := range c {
			inCycle[s] = true
		}
	}
	for _, want := range []string{"red", "green", "yellow"} {
		if !inCycle[want] {
			t.Errorf("state %q not found in any cycle", want)
		}
	}
}

func TestSelfLoop(t *testing.T) {
	m, _ := fsm.NewBuilder("loop").
		State("a", fsm.AsInitial()).
		State("b", fsm.AsFinal()).
		Transition("a", "a", "tick"). // self-loop
		Transition("a", "b", "stop").
		Build()
	r := topology.Analyze(m)
	if !r.HasCycles {
		t.Error("self-loop should be detected as a cycle")
	}
	if len(r.Cycles) == 0 || len(r.Cycles[0]) == 0 || r.Cycles[0][0] != "a" {
		t.Errorf("expected cycle [a], got %v", r.Cycles)
	}
}

func TestMultipleCycles(t *testing.T) {
	// Two independent cycles: a↔b and c↔d, connected by a→c.
	m, _ := fsm.NewBuilder("multi").
		State("a", fsm.AsInitial()).
		State("b").
		State("c").
		State("d").
		Transition("a", "b", "x").
		Transition("b", "a", "y"). // cycle 1: a↔b
		Transition("a", "c", "z").
		Transition("c", "d", "p").
		Transition("d", "c", "q"). // cycle 2: c↔d
		Build()
	r := topology.Analyze(m)
	if len(r.Cycles) < 2 {
		t.Errorf("expected at least 2 cycles, got %d: %v", len(r.Cycles), r.Cycles)
	}
}

// ── Topological order ─────────────────────────────────────────────────────────

func TestTopologicalOrderRespectsDependency(t *testing.T) {
	r := topology.Analyze(linearMachine())
	order := r.TopologicalOrder
	// Linear machine: each state is its own level.
	if len(order) != 3 {
		t.Fatalf("expected 3 levels, got %d: %v", len(order), order)
	}
	want := [][]string{{"a"}, {"b"}, {"c"}}
	for i, level := range want {
		if len(order[i]) != 1 || order[i][0] != level[0] {
			t.Errorf("level %d: want %v, got %v", i, level, order[i])
		}
	}
}

func TestTopologicalOrderSameLevel(t *testing.T) {
	// Diamond: a → b, a → c, b → d, c → d.
	// b and c are independent — they must share a level.
	m, _ := fsm.NewBuilder("diamond").
		State("a", fsm.AsInitial()).
		State("b").
		State("c").
		State("d", fsm.AsFinal()).
		Transition("a", "b", "left").
		Transition("a", "c", "right").
		Transition("b", "d", "done").
		Transition("c", "d", "done2").
		Build()
	r := topology.Analyze(m)
	if len(r.TopologicalOrder) != 3 {
		t.Fatalf("expected 3 levels, got %d: %v", len(r.TopologicalOrder), r.TopologicalOrder)
	}
	if len(r.TopologicalOrder[0]) != 1 || r.TopologicalOrder[0][0] != "a" {
		t.Errorf("level 0: want [a], got %v", r.TopologicalOrder[0])
	}
	mid := r.TopologicalOrder[1]
	if len(mid) != 2 || mid[0] != "b" || mid[1] != "c" {
		t.Errorf("level 1: want [b c], got %v", mid)
	}
	if len(r.TopologicalOrder[2]) != 1 || r.TopologicalOrder[2][0] != "d" {
		t.Errorf("level 2: want [d], got %v", r.TopologicalOrder[2])
	}
}

func TestTopologicalOrderNilWhenCyclic(t *testing.T) {
	if topology.TopologicalOrder(cyclicMachine()) != nil {
		t.Error("expected nil ([][]string) for cyclic machine")
	}
}

// ── Unreachable states ────────────────────────────────────────────────────────

func TestUnreachableState(t *testing.T) {
	m, _ := fsm.NewBuilder("test").
		State("start", fsm.AsInitial()).
		State("end", fsm.AsFinal()).
		State("orphan"). // no transitions in or out from initial
		Transition("start", "end", "finish").
		Build()
	r := topology.Analyze(m)
	if len(r.UnreachableStates) != 1 || r.UnreachableStates[0] != "orphan" {
		t.Errorf("expected [orphan], got %v", r.UnreachableStates)
	}
}

func TestUnreachableChain(t *testing.T) {
	// x → y are reachable only from each other, not from initial.
	m, _ := fsm.NewBuilder("test").
		State("init", fsm.AsInitial()).
		State("done", fsm.AsFinal()).
		State("x").
		State("y").
		Transition("init", "done", "go").
		Transition("x", "y", "hop").
		Build()
	r := topology.Analyze(m)
	unreachable := make(map[string]bool)
	for _, s := range r.UnreachableStates {
		unreachable[s] = true
	}
	if !unreachable["x"] || !unreachable["y"] {
		t.Errorf("expected x and y unreachable, got %v", r.UnreachableStates)
	}
}

// ── Trap states ───────────────────────────────────────────────────────────────

func TestTrapState(t *testing.T) {
	m, _ := fsm.NewBuilder("test").
		State("a", fsm.AsInitial()).
		State("stuck"). // non-final, no outgoing transitions
		State("ok", fsm.AsFinal()).
		Transition("a", "stuck", "bad").
		Transition("a", "ok", "good").
		Build()
	r := topology.Analyze(m)
	if len(r.TrapStates) != 1 || r.TrapStates[0] != "stuck" {
		t.Errorf("expected [stuck], got %v", r.TrapStates)
	}
}

func TestFinalStateIsNotTrap(t *testing.T) {
	// Final states with no outgoing transitions are correct; not a trap.
	r := topology.Analyze(linearMachine())
	if len(r.TrapStates) != 0 {
		t.Errorf("final state should not be reported as trap, got %v", r.TrapStates)
	}
}

// ── Shadow transitions ────────────────────────────────────────────────────────

func TestShadowTransition(t *testing.T) {
	m, _ := fsm.NewBuilder("test").
		State("a", fsm.AsInitial()).
		State("b", fsm.AsFinal()).
		State("c", fsm.AsFinal()).
		Transition("a", "b", "go"). // registered first → active
		Transition("a", "c", "go"). // same (from=a, event=go) → dead
		Build()
	r := topology.Analyze(m)
	if len(r.ShadowTransitions) != 1 {
		t.Fatalf("expected 1 shadow, got %d: %v", len(r.ShadowTransitions), r.ShadowTransitions)
	}
	s := r.ShadowTransitions[0]
	if s.From != "a" || s.Event != "go" {
		t.Errorf("wrong shadow key: from=%q event=%q", s.From, s.Event)
	}
	if s.Active.To != "b" {
		t.Errorf("active.To: want b, got %q", s.Active.To)
	}
	if s.Dead.To != "c" {
		t.Errorf("dead.To: want c, got %q", s.Dead.To)
	}
}

func TestNoShadowForDifferentEvents(t *testing.T) {
	m, _ := fsm.NewBuilder("test").
		State("a", fsm.AsInitial()).
		State("b", fsm.AsFinal()).
		State("c", fsm.AsFinal()).
		Transition("a", "b", "x").
		Transition("a", "c", "y"). // different event, not a shadow
		Build()
	r := topology.Analyze(m)
	if len(r.ShadowTransitions) != 0 {
		t.Errorf("unexpected shadows: %v", r.ShadowTransitions)
	}
}

// ── No-exit states ────────────────────────────────────────────────────────────

func TestNoExitState(t *testing.T) {
	// b and c form a cycle with no way out to final state.
	m, _ := fsm.NewBuilder("test").
		State("a", fsm.AsInitial()).
		State("b").
		State("c").
		State("done", fsm.AsFinal()).
		Transition("a", "b", "enter").
		Transition("b", "c", "next").
		Transition("c", "b", "back").  // b↔c cycle, no exit
		Transition("a", "done", "skip").
		Build()
	r := topology.Analyze(m)
	noExit := make(map[string]bool)
	for _, s := range r.NoExitStates {
		noExit[s] = true
	}
	if !noExit["b"] || !noExit["c"] {
		t.Errorf("expected b and c as no-exit, got %v", r.NoExitStates)
	}
	if noExit["a"] {
		t.Error("a can reach done, should not be no-exit")
	}
	if noExit["done"] {
		t.Error("final state should not be in no-exit")
	}
}

func TestNoExitEmptyWhenNoFinals(t *testing.T) {
	r := topology.Analyze(cyclicMachine())
	if r.NoExitStates != nil {
		t.Errorf("expected nil NoExitStates for machine with no finals, got %v", r.NoExitStates)
	}
}

func TestNoExitUnreachableExcluded(t *testing.T) {
	// "orphan" cannot reach finals, but it's also unreachable — should NOT
	// appear in NoExitStates (it's already in UnreachableStates).
	m, _ := fsm.NewBuilder("test").
		State("a", fsm.AsInitial()).
		State("done", fsm.AsFinal()).
		State("orphan").
		Transition("a", "done", "go").
		Build()
	r := topology.Analyze(m)
	for _, s := range r.NoExitStates {
		if s == "orphan" {
			t.Error("orphan is unreachable and must not appear in NoExitStates")
		}
	}
}

// ── Individual exported functions ────────────────────────────────────────────

func TestIndividualFunctions(t *testing.T) {
	m := linearMachine()

	if cycles := topology.FindCycles(m); len(cycles) != 0 {
		t.Errorf("FindCycles: expected none, got %v", cycles)
	}
	if order := topology.TopologicalOrder(m); order == nil {
		t.Error("TopologicalOrder: expected non-nil for DAG")
	}
	if u := topology.UnreachableStates(m); len(u) != 0 {
		t.Errorf("UnreachableStates: expected none, got %v", u)
	}
	if traps := topology.TrapStates(m); len(traps) != 0 {
		t.Errorf("TrapStates: expected none, got %v", traps)
	}
	if shadows := topology.ShadowTransitions(m); len(shadows) != 0 {
		t.Errorf("ShadowTransitions: expected none, got %v", shadows)
	}
	if exits := topology.NoExitStates(m); len(exits) != 0 {
		t.Errorf("NoExitStates: expected none, got %v", exits)
	}
}

func TestFindCyclesNilForDAG(t *testing.T) {
	if cycles := topology.FindCycles(linearMachine()); len(cycles) != 0 {
		t.Errorf("expected no cycles for linear machine, got %v", cycles)
	}
}

func TestNoExitStatesNilWithoutFinals(t *testing.T) {
	if s := topology.NoExitStates(cyclicMachine()); s != nil {
		t.Errorf("expected nil when no finals, got %v", s)
	}
}

// ── Issues() ─────────────────────────────────────────────────────────────────

func TestIssuesClean(t *testing.T) {
	if topology.Analyze(linearMachine()).Issues() {
		t.Error("clean machine should not have issues")
	}
}

func TestIssuesCyclic(t *testing.T) {
	if !topology.Analyze(cyclicMachine()).Issues() {
		t.Error("cyclic machine should report issues")
	}
}

func TestIssuesTrap(t *testing.T) {
	m, _ := fsm.NewBuilder("t").
		State("a", fsm.AsInitial()).
		State("b"). // trap
		Transition("a", "b", "go").
		Build()
	if !topology.Analyze(m).Issues() {
		t.Error("machine with trap state should report issues")
	}
}

func TestEventGaps(t *testing.T) {
	// Acyclic machine: a →(next)→ b →(done)→ c(final)
	//                  a →(skip)→ c
	// Events: "next", "skip", "done"
	// Gaps: "a" missing "done"; "b" missing "next" and "skip"
	m, _ := fsm.NewBuilder("gaps").
		State("a", fsm.AsInitial()).
		State("b").
		State("c", fsm.AsFinal()).
		Transition("a", "b", "next").
		Transition("a", "c", "skip").
		Transition("b", "c", "done").
		Build()

	report := topology.Analyze(m)

	// EventGaps must not affect Issues() — missing event coverage is informational.
	if report.Issues() {
		t.Error("EventGaps should not contribute to Issues()")
	}

	gapMap := make(map[string][]string)
	for _, g := range report.EventGaps {
		gapMap[g.Event] = g.States
	}

	// "done" only registered from "b" → "a" has a gap
	if states, ok := gapMap["done"]; !ok {
		t.Error("expected gap for event 'done'")
	} else if len(states) != 1 || states[0] != "a" {
		t.Errorf("gap for 'done': got %v, want [a]", states)
	}

	// "next" and "skip" only registered from "a" → "b" has gaps for both
	for _, ev := range []string{"next", "skip"} {
		if states, ok := gapMap[ev]; !ok {
			t.Errorf("expected gap for event %q", ev)
		} else if len(states) != 1 || states[0] != "b" {
			t.Errorf("gap for %q: got %v, want [b]", ev, states)
		}
	}

	// final state "c" must not appear in any gap
	for _, g := range report.EventGaps {
		for _, s := range g.States {
			if s == "c" {
				t.Errorf("final state 'c' should not appear in EventGaps (event %q)", g.Event)
			}
		}
	}
}
