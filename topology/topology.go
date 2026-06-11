// Package topology provides static analysis of an FSM's state graph.
// All checks are non-intrusive: they only run when explicitly called and
// never modify the machine.
package topology

import (
	"sort"

	fsm "github.com/noru/strata"
)

// Report holds the results of a full topology analysis.
type Report struct {
	// HasCycles is true when at least one directed cycle exists.
	HasCycles bool
	// Cycles lists each detected cycle as an ordered slice of state IDs.
	// The implied edge from the last element back to the first closes the loop.
	Cycles [][]string
	// TopologicalOrder groups states into BFS levels: all states within one
	// level are mutually independent and can be processed in any order.
	// It is nil when HasCycles is true.
	TopologicalOrder [][]string
	// UnreachableStates lists states with no path from the initial state.
	UnreachableStates []string
	// TrapStates lists non-final states that have no outgoing transitions.
	// The machine can enter but never leave these states.
	TrapStates []string
	// ShadowTransitions lists transitions that can never fire because an
	// earlier transition with the same (From, Event) pair always matches first.
	ShadowTransitions []ShadowTransition
	// NoExitStates lists reachable states from which no final state can be
	// reached. Empty when the machine defines no final states.
	NoExitStates []string
	// EventGaps lists, for each registered event, which reachable non-final
	// states have no outgoing transition for it. Informational only; these
	// states will return ErrTransitionNotFound (not ErrUnknownEvent) when that
	// event is sent. Not included in Issues().
	EventGaps []EventGap
}

// EventGap describes a registered event that is unhandled in some reachable states.
type EventGap struct {
	// Event is the event name.
	Event string
	// States lists reachable non-final states with no transition for this event.
	States []string
}

// Issues returns true if the report contains any structural problem.
func (r *Report) Issues() bool {
	return r.HasCycles ||
		len(r.UnreachableStates) > 0 ||
		len(r.TrapStates) > 0 ||
		len(r.ShadowTransitions) > 0 ||
		len(r.NoExitStates) > 0
}

// ShadowTransition describes a transition permanently masked by an earlier one.
type ShadowTransition struct {
	From   string
	Event  string
	Active TransitionRef // the transition that will always fire
	Dead   TransitionRef // the one that can never fire
}

// TransitionRef identifies a transition by its endpoints and event name.
type TransitionRef struct {
	From  string
	To    string
	Event string
}

// Analyze runs all topology checks and returns a complete Report.
// Safe to call at any time; does not modify m.
func Analyze(m *fsm.Machine) *Report {
	g := buildGraph(m)
	reachable := bfsReachable(g, g.initial)
	r := &Report{}
	r.Cycles, r.HasCycles = detectCycles(g)
	if !r.HasCycles {
		r.TopologicalOrder = kahnSort(g)
	}
	r.UnreachableStates = collectUnreachable(g, reachable)
	r.TrapStates = collectTraps(g)
	r.ShadowTransitions = detectShadows(m)
	r.EventGaps = collectEventGaps(m, g, reachable)
	if len(g.finals) > 0 {
		noExit := collectNoExit(g, reachable)
		if noExit == nil {
			noExit = []string{}
		}
		r.NoExitStates = noExit
	}
	return r
}

// FindCycles returns all directed cycles in the state graph.
// Each cycle is a slice of state IDs; the last element leads back to the first.
func FindCycles(m *fsm.Machine) [][]string {
	cycles, _ := detectCycles(buildGraph(m))
	return cycles
}

// TopologicalOrder returns states grouped into BFS levels, where every state
// in a level is independent of every other state in that level.
// Returns nil if the graph contains cycles.
func TopologicalOrder(m *fsm.Machine) [][]string {
	g := buildGraph(m)
	_, hasCycles := detectCycles(g)
	if hasCycles {
		return nil
	}
	return kahnSort(g)
}

// UnreachableStates returns states unreachable from the initial state.
func UnreachableStates(m *fsm.Machine) []string {
	g := buildGraph(m)
	return collectUnreachable(g, bfsReachable(g, g.initial))
}

// TrapStates returns non-final states with no outgoing transitions.
func TrapStates(m *fsm.Machine) []string {
	return collectTraps(buildGraph(m))
}

// ShadowTransitions returns transitions masked by an earlier (From, Event) match.
func ShadowTransitions(m *fsm.Machine) []ShadowTransition {
	return detectShadows(m)
}

// NoExitStates returns reachable states from which no final state is reachable.
// Returns nil when the machine has no final states.
func NoExitStates(m *fsm.Machine) []string {
	g := buildGraph(m)
	if len(g.finals) == 0 {
		return nil
	}
	return collectNoExit(g, bfsReachable(g, g.initial))
}

// ── internal ──────────────────────────────────────────────────────────────────

type graph struct {
	states  []string            // sorted for determinism
	adj     map[string][]string // deduplicated, sorted adjacency list
	initial string
	finals  map[string]bool
}

func buildGraph(m *fsm.Machine) *graph {
	g := &graph{
		adj:    make(map[string][]string),
		finals: make(map[string]bool),
	}
	for _, s := range m.States() {
		g.states = append(g.states, s.ID)
		g.adj[s.ID] = nil
		if s.IsInitial {
			g.initial = s.ID
		}
		if s.IsFinal {
			g.finals[s.ID] = true
		}
	}
	sort.Strings(g.states)

	edgeSet := make(map[[2]string]bool)
	for _, t := range m.Transitions() {
		// Ensure both endpoints exist even if not in States() (defensive).
		if _, ok := g.adj[t.From]; !ok {
			g.adj[t.From] = nil
		}
		if _, ok := g.adj[t.To]; !ok {
			g.adj[t.To] = nil
		}
		e := [2]string{t.From, t.To}
		if !edgeSet[e] {
			edgeSet[e] = true
			g.adj[t.From] = append(g.adj[t.From], t.To)
		}
	}
	for k := range g.adj {
		sort.Strings(g.adj[k])
	}
	return g
}

// bfsReachable returns the set of states reachable from `from` via BFS.
func bfsReachable(g *graph, from string) map[string]bool {
	visited := make(map[string]bool)
	if from == "" {
		return visited
	}
	queue := []string{from}
	visited[from] = true
	for len(queue) > 0 {
		v := queue[0]
		queue = queue[1:]
		for _, w := range g.adj[v] {
			if !visited[w] {
				visited[w] = true
				queue = append(queue, w)
			}
		}
	}
	return visited
}

// detectCycles runs a DFS with three-color marking.
// Gray nodes are on the current recursion stack; a back edge to a gray node
// reveals a cycle. The cycle is extracted by slicing the DFS stack.
func detectCycles(g *graph) ([][]string, bool) {
	const (
		white = 0
		gray  = 1
		black = 2
	)
	color := make(map[string]int)
	var cycles [][]string
	var stack []string

	var dfs func(v string)
	dfs = func(v string) {
		color[v] = gray
		stack = append(stack, v)
		for _, w := range g.adj[v] {
			switch color[w] {
			case white:
				dfs(w)
			case gray:
				// Back edge: extract cycle from stack starting at w.
				for i, s := range stack {
					if s == w {
						cycle := make([]string, len(stack)-i)
						copy(cycle, stack[i:])
						cycles = append(cycles, cycle)
						break
					}
				}
			}
		}
		stack = stack[:len(stack)-1]
		color[v] = black
	}

	for _, s := range g.states {
		if color[s] == white {
			dfs(s)
		}
	}
	return cycles, len(cycles) > 0
}

// kahnSort returns states grouped into BFS levels via Kahn's algorithm.
// All states in one level are mutually independent. Within a level, states
// are sorted by ID for determinism. Returns nil if a cycle exists.
func kahnSort(g *graph) [][]string {
	inDeg := make(map[string]int)
	for _, s := range g.states {
		inDeg[s] = 0
	}
	for _, neighbors := range g.adj {
		for _, w := range neighbors {
			inDeg[w]++
		}
	}
	// Seed: g.states is already sorted, so the first level is deterministic.
	var current []string
	for _, s := range g.states {
		if inDeg[s] == 0 {
			current = append(current, s)
		}
	}
	var levels [][]string
	processed := 0
	for len(current) > 0 {
		levels = append(levels, current)
		processed += len(current)
		var next []string
		for _, v := range current {
			for _, w := range g.adj[v] {
				inDeg[w]--
				if inDeg[w] == 0 {
					next = append(next, w)
				}
			}
		}
		sort.Strings(next) // deterministic order within each level
		current = next
	}
	if processed == len(g.states) {
		return levels
	}
	return nil
}

func collectUnreachable(g *graph, reachable map[string]bool) []string {
	var out []string
	for _, s := range g.states {
		if !reachable[s] {
			out = append(out, s)
		}
	}
	return out
}

func collectTraps(g *graph) []string {
	var out []string
	for _, s := range g.states {
		if !g.finals[s] && len(g.adj[s]) == 0 {
			out = append(out, s)
		}
	}
	return out
}

func detectShadows(m *fsm.Machine) []ShadowTransition {
	type key struct{ from, event string }
	first := make(map[key]*fsm.Transition)
	var out []ShadowTransition
	for _, t := range m.Transitions() {
		k := key{t.From, t.Event}
		if prev, ok := first[k]; !ok {
			first[k] = t
		} else {
			out = append(out, ShadowTransition{
				From:   t.From,
				Event:  t.Event,
				Active: TransitionRef{From: prev.From, To: prev.To, Event: prev.Event},
				Dead:   TransitionRef{From: t.From, To: t.To, Event: t.Event},
			})
		}
	}
	return out
}

// collectEventGaps returns, per event, which reachable non-final states have no
// outgoing transition for it. Only events that are missing from at least one
// such state are included.
func collectEventGaps(m *fsm.Machine, g *graph, reachable map[string]bool) []EventGap {
	// Collect all registered events and per-state coverage.
	stateEvents := make(map[string]map[string]bool)
	allEvents := make(map[string]bool)
	for _, t := range m.Transitions() {
		allEvents[t.Event] = true
		if stateEvents[t.From] == nil {
			stateEvents[t.From] = make(map[string]bool)
		}
		stateEvents[t.From][t.Event] = true
	}
	if len(allEvents) == 0 {
		return nil
	}

	gapsByEvent := make(map[string][]string)
	for _, s := range m.States() {
		if !reachable[s.ID] || s.IsFinal {
			continue
		}
		for ev := range allEvents {
			if !stateEvents[s.ID][ev] {
				gapsByEvent[ev] = append(gapsByEvent[ev], s.ID)
			}
		}
	}

	sortedEvents := make([]string, 0, len(gapsByEvent))
	for ev := range gapsByEvent {
		sortedEvents = append(sortedEvents, ev)
	}
	sort.Strings(sortedEvents)

	gaps := make([]EventGap, 0, len(sortedEvents))
	for _, ev := range sortedEvents {
		states := gapsByEvent[ev]
		sort.Strings(states)
		gaps = append(gaps, EventGap{Event: ev, States: states})
	}
	return gaps
}

// collectNoExit finds reachable states from which no final state is reachable.
// It builds a reverse graph and runs BFS backwards from all final states;
// any reachable state not visited by that BFS has no path to a final state.
func collectNoExit(g *graph, reachable map[string]bool) []string {
	radj := make(map[string][]string, len(g.states))
	for _, s := range g.states {
		radj[s] = nil
	}
	for v, neighbors := range g.adj {
		for _, w := range neighbors {
			radj[w] = append(radj[w], v)
		}
	}

	canReachFinal := make(map[string]bool, len(g.finals))
	queue := make([]string, 0, len(g.finals))
	for f := range g.finals {
		canReachFinal[f] = true
		queue = append(queue, f)
	}
	for len(queue) > 0 {
		v := queue[0]
		queue = queue[1:]
		for _, w := range radj[v] {
			if !canReachFinal[w] {
				canReachFinal[w] = true
				queue = append(queue, w)
			}
		}
	}

	var out []string
	for _, s := range g.states {
		if reachable[s] && !canReachFinal[s] {
			out = append(out, s)
		}
	}
	return out
}
