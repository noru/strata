package dsl

import (
	"bufio"
	"fmt"
	"strings"

	fsm "github.com/noru/strata"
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
func FromMermaid(input string, opts ...fsm.Option) (*fsm.Machine, error) {
	return FromMermaidAs(input, "imported", opts...)
}

// FromMermaidAs parses a Mermaid stateDiagram-v2 string into a Machine with the given ID.
// Optional fsm.Option values (e.g. fsm.WithHistorySize) are forwarded to the builder.
//
// Supported syntax:
//   - Transitions:       from --> to : event   or   from --> to: event
//   - Eventless:         from --> to            (event defaults to destination state ID)
//   - Composite states:  state NAME { ... }    (mapped to strata sub-machines)
//   - Initial/final:     [*] --> STATE  /  STATE --> [*]
//   - State aliases:     STATE: label           (state registered; label ignored)
//   - Note blocks:       note … end note        (skipped)
//   - Comments:          %% …                   (skipped)
func FromMermaidAs(input, id string, opts ...fsm.Option) (*fsm.Machine, error) {
	lines := scanLines(input)
	pr := parseLines(lines)
	return buildMachine(id, pr, opts...)
}

// ── internal types ─────────────────────────────────────────────────────────────

type prEdge struct{ from, to, event string }

type prState struct {
	id         string
	subContent []string // non-nil only for composite states
}

type parseResult struct {
	initial    string
	finals     map[string]bool
	states     map[string]*prState
	stateOrder []string // insertion order → deterministic machine layout
	edges      []prEdge
}

func newParseResult() *parseResult {
	return &parseResult{
		finals: make(map[string]bool),
		states: make(map[string]*prState),
	}
}

func (pr *parseResult) ensureState(id string) {
	if _, ok := pr.states[id]; !ok {
		pr.states[id] = &prState{id: id}
		pr.stateOrder = append(pr.stateOrder, id)
	}
}

// ── scanning & parsing ─────────────────────────────────────────────────────────

func scanLines(input string) []string {
	var lines []string
	sc := bufio.NewScanner(strings.NewReader(input))
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}
	return lines
}

func parseLines(raw []string) *parseResult {
	pr := newParseResult()
	i := 0
	for i < len(raw) {
		line := strings.TrimSpace(raw[i])
		i++

		if line == "" || line == "stateDiagram-v2" || strings.HasPrefix(line, "%%") {
			continue
		}

		// Note blocks — skip until "end note"
		if strings.HasPrefix(line, "note ") {
			for i < len(raw) {
				l := strings.TrimSpace(raw[i])
				i++
				if l == "end note" {
					break
				}
			}
			continue
		}

		// Composite state: state NAME {
		if strings.HasPrefix(line, "state ") && strings.HasSuffix(line, " {") {
			name := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(line, "state "), " {"))
			subLines, next := collectBlock(raw, i)
			i = next
			pr.ensureState(name)
			pr.states[name].subContent = subLines
			continue
		}

		// Initial: [*] --> STATE
		if strings.HasPrefix(line, "[*] --> ") {
			s := strings.TrimSpace(strings.TrimPrefix(line, "[*] --> "))
			if pr.initial == "" {
				pr.initial = s
			}
			pr.ensureState(s)
			continue
		}

		// Final: STATE --> [*]
		if strings.HasSuffix(line, " --> [*]") {
			s := strings.TrimSpace(strings.TrimSuffix(line, " --> [*]"))
			pr.finals[s] = true
			pr.ensureState(s)
			continue
		}

		// Transition: from --> to [: event]
		if idx := strings.Index(line, " --> "); idx >= 0 {
			from := strings.TrimSpace(line[:idx])
			rest := strings.TrimSpace(line[idx+5:])
			to, event, hasEvent := splitToEvent(rest)
			if !hasEvent {
				event = to // eventless transition: use destination ID as event name
			}
			if from != "" && to != "" && event != "" {
				pr.ensureState(from)
				pr.ensureState(to)
				pr.edges = append(pr.edges, prEdge{from, to, event})
			}
			continue
		}

		// State alias: ID: label  — register state, ignore label
		if ci := strings.Index(line, ": "); ci > 0 {
			candidate := strings.TrimSpace(line[:ci])
			if isStateID(candidate) {
				pr.ensureState(candidate)
			}
		}
	}
	return pr
}

// collectBlock collects the lines inside a `{ … }` block.
// start is the index immediately after the line that opened the block.
// Returns the inner lines and the index after the closing `}`.
func collectBlock(raw []string, start int) (inner []string, next int) {
	depth := 1
	i := start
	for i < len(raw) {
		l := strings.TrimSpace(raw[i])
		i++
		if strings.HasSuffix(l, "{") {
			depth++
			inner = append(inner, l)
		} else if l == "}" {
			depth--
			if depth == 0 {
				break
			}
			inner = append(inner, l)
		} else {
			inner = append(inner, l)
		}
	}
	return inner, i
}

// splitToEvent parses the "to : event" or "to: event" part of a transition line.
// Accepts " : " (spaced) and ": " (compact) as the separator.
func splitToEvent(rest string) (to, event string, hasEvent bool) {
	if before, after, ok := strings.Cut(rest, " : "); ok {
		return strings.TrimSpace(before), strings.TrimSpace(after), true
	}
	if before, after, ok := strings.Cut(rest, ": "); ok {
		return strings.TrimSpace(before), strings.TrimSpace(after), true
	}
	return strings.TrimSpace(rest), "", false
}

// isStateID returns true when s can be a Mermaid state identifier (no whitespace).
func isStateID(s string) bool {
	return s != "" && !strings.ContainsAny(s, " \t")
}

// ── machine building ───────────────────────────────────────────────────────────

func buildMachine(id string, pr *parseResult, opts ...fsm.Option) (*fsm.Machine, error) {
	b := fsm.NewBuilder(id, opts...)

	// Recursively build sub-machines for composite states first.
	subMachines := map[string]*fsm.Machine{}
	for _, sid := range pr.stateOrder {
		ps := pr.states[sid]
		if len(ps.subContent) == 0 {
			continue
		}
		sub, err := buildMachine(id+"_"+sid, parseLines(ps.subContent), opts...)
		if err != nil {
			return nil, fmt.Errorf("composite state %q: %w", sid, err)
		}
		subMachines[sid] = sub
	}

	// Register states in insertion order.
	for _, sid := range pr.stateOrder {
		var opts []fsm.StateOption
		if sid == pr.initial {
			opts = append(opts, fsm.AsInitial())
		}
		if pr.finals[sid] {
			opts = append(opts, fsm.AsFinal())
		}
		if sub, ok := subMachines[sid]; ok {
			opts = append(opts, fsm.WithSubMachine(sub))
		}
		b.State(sid, opts...)
	}

	// Register transitions.
	for _, e := range pr.edges {
		b.Transition(e.from, e.to, e.event)
	}

	return b.Build()
}
