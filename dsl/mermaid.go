package dsl

import (
	"bufio"
	"fmt"
	"strings"
	fsm "github.com/dxiu/strata"
)

// ToMermaid converts a Machine to a Mermaid stateDiagram-v2 string.
func ToMermaid(m *fsm.Machine) string {
	var sb strings.Builder
	sb.WriteString("stateDiagram-v2\n")
	for _, s := range m.States() {
		if s.IsInitial {
			fmt.Fprintf(&sb, "    [*] --> %s\n", s.ID)
		}
	}
	for _, t := range m.Transitions() {
		fmt.Fprintf(&sb, "    %s --> %s : %s\n", t.From, t.To, t.Event)
	}
	for _, s := range m.States() {
		if s.IsFinal {
			fmt.Fprintf(&sb, "    %s --> [*]\n", s.ID)
		}
	}
	return sb.String()
}

// FromMermaid parses a Mermaid stateDiagram-v2 string into a Machine with ID "imported".
func FromMermaid(input string) (*fsm.Machine, error) {
	return FromMermaidAs(input, "imported")
}

// FromMermaidAs parses a Mermaid stateDiagram-v2 string into a Machine with the given ID.
// Only topology is recovered; runtime actions/guards are not serialized.
func FromMermaidAs(input, id string) (*fsm.Machine, error) {
	b := fsm.NewBuilder(id)
	stateSet := map[string]struct{}{}
	initialState := ""
	finalStates := map[string]struct{}{}
	type edge struct{ from, to, event string }
	var edges []edge

	scanner := bufio.NewScanner(strings.NewReader(input))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || line == "stateDiagram-v2" {
			continue
		}
		if strings.HasPrefix(line, "[*] --> ") {
			initialState = strings.TrimPrefix(line, "[*] --> ")
			stateSet[initialState] = struct{}{}
			continue
		}
		if strings.HasSuffix(line, " --> [*]") {
			s := strings.TrimSuffix(line, " --> [*]")
			finalStates[s] = struct{}{}
			stateSet[s] = struct{}{}
			continue
		}
		parts := strings.SplitN(line, " --> ", 2)
		if len(parts) != 2 {
			continue
		}
		fromState := strings.TrimSpace(parts[0])
		rest := strings.SplitN(parts[1], " : ", 2)
		if len(rest) != 2 {
			continue
		}
		toState := strings.TrimSpace(rest[0])
		event := strings.TrimSpace(rest[1])
		stateSet[fromState] = struct{}{}
		stateSet[toState] = struct{}{}
		edges = append(edges, edge{fromState, toState, event})
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}

	for sid := range stateSet {
		var opts []fsm.StateOption
		if sid == initialState {
			opts = append(opts, fsm.AsInitial())
		}
		if _, ok := finalStates[sid]; ok {
			opts = append(opts, fsm.AsFinal())
		}
		b.State(sid, opts...)
	}
	for _, e := range edges {
		b.Transition(e.from, e.to, e.event)
	}
	return b.Build()
}
