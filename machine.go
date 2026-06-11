package fsm

import "sync"

// Machine is the core finite state machine.
type Machine struct {
	id          string
	states      map[string]*State
	transitions []*Transition
	knownEvents map[string]bool
	current     string
	previous    string
	started     int
	hooks       *Hooks
	history     *History
	opts        options
	mu          sync.RWMutex
}

// New creates a new Machine with the given id.
func New(id string, optFns ...Option) *Machine {
	m := &Machine{
		id:          id,
		states:      make(map[string]*State),
		knownEvents: make(map[string]bool),
		hooks:       &Hooks{},
	}
	for _, fn := range optFns {
		fn(&m.opts)
	}
	if m.opts.historyMaxSize > 0 {
		m.history = newHistory(m.opts.historyMaxSize)
	}
	return m
}

// AddState registers a state. Returns error on duplicate.
func (m *Machine) AddState(s *State) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.states[s.ID]; exists {
		return ErrDuplicateState
	}
	m.states[s.ID] = s
	return nil
}

// AddTransition registers a transition.
func (m *Machine) AddTransition(t *Transition) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.transitions = append(m.transitions, t)
	m.knownEvents[t.Event] = true
}

// SetHooks replaces the hooks configuration.
func (m *Machine) SetHooks(h *Hooks) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.hooks = h
}

// Start initialises the machine and enters the initial state.
func (m *Machine) Start() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.current != "" {
		return ErrAlreadyStarted
	}
	initial, err := m.findInitial()
	if err != nil {
		return err
	}
	m.current = initial.ID
	m.started++
	m.startSubMachineIfNeeded(initial)
	ctx := &Context{Machine: m, To: initial.ID, Data: map[string]any{}}
	m.runActions(initial.OnEnter, ctx)
	if m.hooks.OnEnterState != nil {
		m.hooks.OnEnterState(initial, ctx)
	}
	return nil
}

// Current returns the current state ID.
func (m *Machine) Current() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.current
}

// IsFinished returns true if the machine is in a final state.
func (m *Machine) IsFinished() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	s, ok := m.states[m.current]
	return ok && s.IsFinal
}

// ID returns the machine id.
func (m *Machine) ID() string { return m.id }

// Send processes an event and executes the first matching transition.
func (m *Machine) Send(e Event) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.current == "" {
		return ErrNotStarted
	}
	cur := m.states[m.current]
	if cur.IsFinal {
		return ErrInFinalState
	}
	if !m.knownEvents[e.Name] {
		return ErrUnknownEvent
	}
	t := m.findTransition(m.current, e.Name)
	if t == nil {
		return ErrTransitionNotFound
	}
	ctx := &Context{
		Event:   e,
		Machine: m,
		From:    m.current,
		To:      t.To,
		Data:    payloadToData(e.Payload),
	}
	if m.hooks.BeforeTransition != nil {
		if err := m.hooks.BeforeTransition(ctx); err != nil {
			return err
		}
	}
	for _, g := range t.Guards {
		if !g(ctx) {
			return ErrGuardRejected
		}
	}
	if m.hooks.OnExitState != nil {
		m.hooks.OnExitState(cur, ctx)
	}
	m.runActions(cur.OnExit, ctx)
	m.runActions(t.Actions, ctx)
	if cur.SubMachine != nil {
		cur.SubMachine.reset()
	}
	next := m.states[t.To]
	m.previous = m.current
	m.current = t.To
	m.startSubMachineIfNeeded(next)
	m.runActions(next.OnEnter, ctx)
	if m.hooks.OnEnterState != nil {
		m.hooks.OnEnterState(next, ctx)
	}
	if m.history != nil {
		m.history.record(m.id, ctx.From, ctx.To, e.Name, nil)
	}
	if m.hooks.AfterTransition != nil {
		m.hooks.AfterTransition(ctx)
	}
	if next.IsFinal && m.hooks.OnFinalState != nil {
		m.hooks.OnFinalState(next, ctx)
	}
	return nil
}

func (m *Machine) findInitial() (*State, error) {
	for _, s := range m.states {
		if s.IsInitial {
			return s, nil
		}
	}
	return nil, ErrNoInitialState
}

func (m *Machine) findTransition(from, event string) *Transition {
	for _, t := range m.transitions {
		if t.From == from && t.Event == event {
			return t
		}
	}
	return nil
}

func (m *Machine) runActions(actions []Action, ctx *Context) {
	for _, a := range actions {
		if err := a(ctx); err != nil && m.hooks.OnError != nil {
			m.hooks.OnError(err, ctx)
		}
	}
}

// History returns the history recorder, or nil if not configured.
func (m *Machine) History() *History {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.history
}

// Activations returns how many times this machine has been started.
// For sub-machines this equals the number of times the parent entered the composite state.
func (m *Machine) Activations() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.started
}

// Previous returns the state the machine was in before the last transition,
// or an empty string if no transition has occurred yet.
func (m *Machine) Previous() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.previous
}

// StartAt initialises the machine at an arbitrary state without replaying transitions.
// Useful for restoring persisted state or setting up tests at a specific point.
//
// An optional predecessor state may be provided: StartAt("C", "B") asserts that a
// B→C transition exists and records B as the previous state. Returns
// ErrInvalidPredecessor when no such transition is registered.
func (m *Machine) StartAt(to string, predecessor ...string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.current != "" {
		return ErrAlreadyStarted
	}
	toState, ok := m.states[to]
	if !ok {
		return ErrStateNotFound
	}
	if len(predecessor) > 0 && predecessor[0] != "" {
		from := predecessor[0]
		if _, ok := m.states[from]; !ok {
			return ErrStateNotFound
		}
		if !m.hasDirectTransition(from, to) {
			return ErrInvalidPredecessor
		}
		m.previous = from
	}
	m.started++
	m.current = to
	m.startSubMachineIfNeeded(toState)
	return nil
}

func (m *Machine) hasDirectTransition(from, to string) bool {
	for _, t := range m.transitions {
		if t.From == from && t.To == to {
			return true
		}
	}
	return false
}

// payloadToData returns a fresh map pre-populated from the event payload when it
// is a map[string]any, so actions can use ctx.Data["key"] directly.
// For other payload types the map is empty; the typed value is still on ctx.Event.Payload.
func payloadToData(payload any) map[string]any {
	if m, ok := payload.(map[string]any); ok {
		out := make(map[string]any, len(m))
		for k, v := range m {
			out[k] = v
		}
		return out
	}
	return map[string]any{}
}

// reset clears started and current, recursively resetting any nested sub-machines.
// Called when the parent machine exits a composite state.
func (m *Machine) reset() {
	m.current = ""
	m.previous = ""
	for _, s := range m.states {
		if s.SubMachine != nil {
			s.SubMachine.reset()
		}
	}
}

// States returns a snapshot of all registered states.
func (m *Machine) States() []*State {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]*State, 0, len(m.states))
	for _, s := range m.states {
		out = append(out, s)
	}
	return out
}

// Transitions returns a snapshot of all registered transitions.
func (m *Machine) Transitions() []*Transition {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]*Transition, len(m.transitions))
	copy(out, m.transitions)
	return out
}
