package dateval

import "time" // For time.Date when normalizing location

// Validator holds a parser + rules + configuration options.
type Validator struct {
	parser *Parser // Parser used to convert input to time.Time
	rules  []Rule  // List of validation rules
	opts   options // Internal options (context builder)
}

// Result is what Validate returns.
type Result struct {
	Parsed   *Parsed           // Successfully parsed value (nil if parse failed)
	Errors   []ValidationError // List of validation errors
	Warnings []string          // Placeholder for future warning support
}

// NewValidator constructs a Validator directly from components.
func NewValidator(parser *Parser, rules []Rule, optFns ...Option) *Validator {
	var o options               // Start with zero-value options
	for _, fn := range optFns { // Apply each Option
		fn(&o)
	}
	return &Validator{
		parser: parser,
		rules:  rules,
		opts:   o,
	}
}

// ValidatorBuilder helps build a Validator with chainable methods.
type ValidatorBuilder struct {
	parser *Parser  // Parser being configured
	rules  []Rule   // Collected rules
	opts   []Option // Collected option functions
}

// Builder returns a new builder with default parser.
func Builder() *ValidatorBuilder {
	return &ValidatorBuilder{parser: NewParser()}
}

// Parser replaces the default parser with a custom one.
func (b *ValidatorBuilder) Parser(p *Parser) *ValidatorBuilder {
	b.parser = p
	return b
}

// Rules appends rules to the builder.
func (b *ValidatorBuilder) Rules(r ...Rule) *ValidatorBuilder {
	b.rules = append(b.rules, r...)
	return b
}

// Options appends Option functions to the builder.
func (b *ValidatorBuilder) Options(o ...Option) *ValidatorBuilder {
	b.opts = append(b.opts, o...)
	return b
}

// Compile builds a Validator from the builder’s state.
func (b *ValidatorBuilder) Compile() *Validator {
	return NewValidator(b.parser, b.rules, b.opts...)
}

// Validate performs parsing + optional location normalization + rule checks.
func (v *Validator) Validate(raw any) Result {
	ctx := buildContext(&v.opts)            // Build context (with Now + Location)
	parsed, err := v.parser.Parse(raw, ctx) // Try to parse input
	if err != nil {                         // If parse failed
		return Result{
			Parsed: nil,
			Errors: []ValidationError{*err}, // Return one parse error
		}
	}
	// Location normalization (if user requested a default/assumed location)
	if v.opts.defaultLocation != nil {
		if parsed.Time.Location() != v.opts.defaultLocation {
			if v.opts.assumeLocation {
				// Reinterpret same clock time with new location (no instant change)
				wall := parsed.Time
				parsed.Time = time.Date(
					wall.Year(), wall.Month(), wall.Day(),
					wall.Hour(), wall.Minute(), wall.Second(), wall.Nanosecond(),
					v.opts.defaultLocation,
				)
			} else {
				// Convert actual instant to desired location (keeps absolute time)
				parsed.Time = parsed.Time.In(v.opts.defaultLocation)
			}
		}
	}

	var errs []ValidationError  // Collect validation errors
	for _, r := range v.rules { // Run each rule in order
		if e := r.Validate(parsed, ctx); e != nil {
			errs = append(errs, *e)
		}
	}
	return Result{
		Parsed: &parsed, // Parsed pointer for convenience
		Errors: errs,
	}
}

// OK returns true if there are zero errors.
func (r Result) OK() bool { return len(r.Errors) == 0 }
