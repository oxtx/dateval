package dateval // Same package name

import "time" // Import time for time-related types

// Context holds data that rules may use (like current time).
type Context struct {
	Now      time.Time      // The "current" time (can be overridden for tests)
	Location *time.Location // Default location for normalization
}

// Option is a function that mutates internal options (functional options pattern).
type Option func(*options)

// options stores internal settings while building the validator.
type options struct {
	defaultLocation *time.Location   // Location to apply
	assumeLocation  bool             // Whether to re-interpret wall clock vs convert
	nowFunc         func() time.Time // Function returning "now"
}

// DefaultLocation sets a default location and converts parsed times into it.
func DefaultLocation(loc *time.Location) Option {
	return func(o *options) { o.defaultLocation = loc }
}

// AssumeLocation sets a location but does NOT shift clock time (keeps hour/minute).
func AssumeLocation(loc *time.Location) Option {
	return func(o *options) {
		o.defaultLocation = loc
		o.assumeLocation = true
	}
}

// WithNow injects a fixed "now" time (good for deterministic tests).
func WithNow(now time.Time) Option {
	return func(o *options) { o.nowFunc = func() time.Time { return now } }
}

// buildContext constructs the public Context using options.
// If no nowFunc is given, we use current UTC time.
func buildContext(opts *options) Context {
	now := time.Now().UTC()  // Start with real current time in UTC
	if opts.nowFunc != nil { // If user provided a fixed now function
		now = opts.nowFunc() // Use that instead
	}
	return Context{
		Now:      now,
		Location: opts.defaultLocation,
	}
}
