package jsonifier

// Options configures the behavior of the JSON formatter.
type Options struct {
	// Indent is the number of spaces to use for indentation.
	Indent int
	// UseTabs indicates whether to use tabs for indentation instead of spaces.
	UseTabs bool
	// EscapeHTML indicates whether to escape HTML characters (<, >, &, etc.).
	EscapeHTML bool
	// Compact indicates if the output should be compact (minified).
	Compact bool
}

// DefaultOptions returns a sensible default configuration.
func DefaultOptions() Options {
	return Options{
		Indent:     2,
		UseTabs:    false,
		EscapeHTML: false,
		Compact:    false,
	}
}
