package fsm

// Event is the trigger that drives transitions.
type Event struct {
	Name    string
	Payload any
}

// Action is a side-effect executed on entry, exit, or during a transition.
type Action func(ctx *Context) error

// Guard is a predicate that must return true for a transition to proceed.
type Guard func(ctx *Context) bool

// State represents a single node in the state machine.
type State struct {
	ID         string
	IsInitial  bool
	IsFinal    bool
	OnEnter    []Action
	OnExit     []Action
	SubMachine *Machine
}

// Transition defines a directed edge between two states.
type Transition struct {
	From    string
	To      string
	Event   string
	Guards  []Guard
	Actions []Action
}

// Context is passed to every Action and Guard during a transition.
type Context struct {
	Event   Event
	Machine *Machine
	From    string
	To      string
	Data    map[string]any
}

// Hooks contains optional lifecycle callbacks.
type Hooks struct {
	BeforeTransition func(ctx *Context) error
	AfterTransition  func(ctx *Context)
	OnEnterState     func(state *State, ctx *Context)
	OnExitState      func(state *State, ctx *Context)
	OnFinalState     func(state *State, ctx *Context)
	OnError          func(err error, ctx *Context)
}
