package fsm

import "errors"

var (
	ErrStateNotFound      = errors.New("fsm: state not found")
	ErrTransitionNotFound = errors.New("fsm: no valid transition for event from current state")
	ErrUnknownEvent       = errors.New("fsm: event not registered in any transition")
	ErrInvalidPredecessor = errors.New("fsm: no transition exists between predecessor and target state")
	ErrAlreadyStarted     = errors.New("fsm: machine already started")
	ErrNotStarted         = errors.New("fsm: machine not started")
	ErrGuardRejected      = errors.New("fsm: transition rejected by guard")
	ErrInFinalState       = errors.New("fsm: machine is in final state")
	ErrDuplicateState     = errors.New("fsm: duplicate state id")
	ErrNoInitialState     = errors.New("fsm: no initial state defined")
)
