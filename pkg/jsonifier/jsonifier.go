package jsonifier

// Jsonifier is the core facade for JSON formatting and manipulation.
type Jsonifier struct {
	opts Options
}

// New creates a new Jsonifier with default options.
func New() *Jsonifier {
	return &Jsonifier{
		opts: DefaultOptions(),
	}
}

// NewWithOptions creates a new Jsonifier with the provided options.
func NewWithOptions(opts Options) *Jsonifier {
	return &Jsonifier{
		opts: opts,
	}
}
