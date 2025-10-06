package parallel

// Options ...
type Options struct {
	maxParallel int64
	hooks       RunnerHooks
}

// Option ...
type Option func(*Options)

// NewOptions ...
func NewOptions(options ...Option) *Options {
	// default options
	opts := &Options{
		// unlimited parallelism
		maxParallel: 0,
	}

	for _, o := range options {
		o(opts)
	}

	return opts
}

// WithMaxParallel is used to set the number of tasks which is allowed to run in parallel
func WithMaxParallel(n int64) Option {
	return func(o *Options) {
		o.maxParallel = n
	}
}

// WithHooks is used to attach RunnerHooks
func WithHooks(hooks RunnerHooks) Option {
	return func(o *Options) {
		o.hooks = hooks
	}
}
