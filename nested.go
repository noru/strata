package fsm

// SubMachine returns the active sub-machine if the current state has one.
func (m *Machine) SubMachine() *Machine {
	m.mu.RLock()
	defer m.mu.RUnlock()
	cur, ok := m.states[m.current]
	if !ok || cur.SubMachine == nil {
		return nil
	}
	return cur.SubMachine
}

// SendToSub forwards an event to the current state's sub-machine.
// When the sub-machine reaches a final state, the parent receives "sub_<finalStateID>"
// (e.g. sub-machine ending in "verified" triggers "sub_verified" on the parent).
func (m *Machine) SendToSub(e Event) error {
	sub := m.SubMachine()
	if sub == nil {
		return ErrStateNotFound
	}
	if sub.current == "" {
		if err := sub.Start(); err != nil {
			return err
		}
	}
	if err := sub.Send(e); err != nil {
		return err
	}
	if sub.IsFinished() {
		return m.Send(Event{Name: "sub_" + sub.Current()})
	}
	return nil
}

// startSubMachineIfNeeded auto-starts a sub-machine when entering its parent state.
func (m *Machine) startSubMachineIfNeeded(state *State) {
	if state.SubMachine != nil && state.SubMachine.current == "" {
		_ = state.SubMachine.Start()
	}
}
