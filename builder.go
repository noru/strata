package fsm

// StateOption modifies a state during construction.
type StateOption func(*State)

// AsInitial marks the state as the initial state.
func AsInitial() StateOption { return func(s *State) { s.IsInitial = true } }

// AsFinal marks the state as a final state.
func AsFinal() StateOption { return func(s *State) { s.IsFinal = true } }

// WithSubMachine attaches a sub-machine to the state.
func WithSubMachine(sub *Machine) StateOption { return func(s *State) { s.SubMachine = sub } }

// Builder constructs a Machine fluently.
type Builder struct {
	id          string
	states      []*State
	transitions []*Transition
	hooks       *Hooks
	machineOpts []Option
	errs        []error
}

// NewBuilder creates a new Builder for a machine with the given id.
func NewBuilder(id string, opts ...Option) *Builder {
	return &Builder{id: id, machineOpts: opts}
}

// State adds a state with optional modifiers.
func (b *Builder) State(id string, opts ...StateOption) *Builder {
	s := &State{ID: id}
	for _, o := range opts {
		o(s)
	}
	b.states = append(b.states, s)
	return b
}

// Transition adds a transition.
func (b *Builder) Transition(from, to, event string, guards ...Guard) *Builder {
	b.transitions = append(b.transitions, &Transition{
		From:   from,
		To:     to,
		Event:  event,
		Guards: guards,
	})
	return b
}

// TransitionWithActions adds a transition with actions.
func (b *Builder) TransitionWithActions(from, to, event string, actions []Action, guards ...Guard) *Builder {
	b.transitions = append(b.transitions, &Transition{
		From:    from,
		To:      to,
		Event:   event,
		Actions: actions,
		Guards:  guards,
	})
	return b
}

// WithHooks attaches lifecycle hooks.
func (b *Builder) WithHooks(h *Hooks) *Builder {
	b.hooks = h
	return b
}

// Build constructs and returns the Machine, or an error if the definition is invalid.
func (b *Builder) Build() (*Machine, error) {
	if len(b.errs) > 0 {
		return nil, b.errs[0]
	}
	m := New(b.id, b.machineOpts...)
	for _, s := range b.states {
		if err := m.AddState(s); err != nil {
			return nil, err
		}
	}
	for _, t := range b.transitions {
		m.AddTransition(t)
	}
	if b.hooks != nil {
		m.SetHooks(b.hooks)
	}
	return m, nil
}
