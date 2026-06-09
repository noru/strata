package fsm

type options struct {
	historyMaxSize int
}

// Option is a functional option for Machine.
type Option func(*options)

// WithHistorySize enables history recording up to n entries.
func WithHistorySize(n int) Option {
	return func(o *options) { o.historyMaxSize = n }
}
