package migrate

type Options struct {
	migrationsPath string
	dir            direction
	assertVersion  uint
}

type Option = func(o *Options)
type Version = uint

func NewOptions(assertVersion Version, opts ...Option) *Options {
	o := &Options{
		assertVersion: assertVersion,
	}

	for _, op := range opts {
		op(o)
	}

	return o
}

func UpWithMigrations(path string) Option {
	return func(o *Options) {
		o.dir = up
		o.migrationsPath = path
	}
}

func DownWithMigrations(path string) Option {
	return func(o *Options) {
		o.dir = down
		o.migrationsPath = path
	}
}
