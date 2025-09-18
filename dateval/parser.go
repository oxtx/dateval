package dateval

import (
	"fmt"     // For formatting type names
	"strconv" // For converting strings to integers
	"strings" // For trimming spaces
	"time"    // For parsing times
)

// Parsed holds the successfully parsed time plus meta info.
type Parsed struct {
	Time       time.Time // The parsed timestamp
	Raw        any       // Original input as provided
	Normalized bool      // True if we modified it (e.g. date-only -> midnight)
}

// Parser knows how to interpret raw inputs into time.Time values.
type Parser struct {
	layouts         []string // Full timestamp layouts
	allowEpoch      bool     // Whether to treat integers/strings as epoch seconds
	dateOnlyLayouts []string // Layouts that only contain a date (no time of day)
}

// NewParser returns a parser with some default layouts.
func NewParser() *Parser {
	return &Parser{
		layouts: []string{
			time.RFC3339,                // Standard RFC3339
			"2006-01-02T15:04:05Z07:00", // Another ISO-like variant
			"2006-01-02 15:04:05",       // Space separated layout
		},
		dateOnlyLayouts: []string{"2006-01-02"}, // Simple YYYY-MM-DD
		allowEpoch:      true,                   // Allow epoch by default
	}
}

// AcceptLayouts appends additional full datetime layouts.
func (p *Parser) AcceptLayouts(layouts ...string) *Parser {
	p.layouts = append(p.layouts, layouts...)
	return p // Enable chaining
}

// AcceptDateOnly appends additional date-only layouts.
func (p *Parser) AcceptDateOnly(layouts ...string) *Parser {
	p.dateOnlyLayouts = append(p.dateOnlyLayouts, layouts...)
	return p
}

// AllowEpochSeconds sets whether epoch (UNIX seconds) input is allowed.
func (p *Parser) AllowEpochSeconds(b bool) *Parser {
	p.allowEpoch = b
	return p
}

// Parse tries to interpret raw input into a Parsed value.
// It returns a Parsed plus optional *ValidationError.
func (p *Parser) Parse(raw any, ctx Context) (Parsed, *ValidationError) {
	switch v := raw.(type) { // Type switch to handle different input kinds
	case time.Time:
		return Parsed{Time: v, Raw: raw}, nil
	case *time.Time:
		if v == nil {
			return Parsed{}, newError(ErrCodeParseFailure, "nil *time.Time", nil)
		}
		return Parsed{Time: *v, Raw: raw}, nil
	case string:
		s := strings.TrimSpace(v) // Remove surrounding spaces
		if s == "" {
			return Parsed{}, newError(ErrCodeParseFailure, "empty string", nil)
		}
		// Try full timestamp layouts first
		for _, l := range p.layouts {
			if t, err := time.Parse(l, s); err == nil {
				return Parsed{Time: t, Raw: raw}, nil
			}
		}
		// Try date-only layouts next
		for _, l := range p.dateOnlyLayouts {
			if t, err := time.Parse(l, s); err == nil {
				loc := time.UTC // Default to UTC if no location set
				if ctx.Location != nil {
					loc = ctx.Location // Use user-specified location if provided
				}
				// Build a midnight time in the chosen location
				tt := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc)
				return Parsed{Time: tt, Raw: raw, Normalized: true}, nil
			}
		}
		// If allowed and numeric, treat as epoch seconds
		if p.allowEpoch && isAllDigits(s) {
			if sec, err := strconv.ParseInt(s, 10, 64); err == nil {
				return Parsed{Time: time.Unix(sec, 0).UTC(), Raw: raw}, nil
			}
		}
		// Nothing matched => parsing failed
		return Parsed{}, newError(ErrCodeParseFailure, "unrecognized date format", map[string]string{"value": s})
	case int64:
		if p.allowEpoch {
			return Parsed{Time: time.Unix(v, 0).UTC(), Raw: raw}, nil
		}
		return Parsed{}, newError(ErrCodeParseFailure, "epoch not allowed", nil)
	default:
		// Unsupported type (e.g., float, struct)
		return Parsed{}, newError(ErrCodeParseFailure, "unsupported type", map[string]string{"type": typeName(raw)})
	}
}

// isAllDigits returns true if every rune is '0'..'9'.
func isAllDigits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return len(s) > 0
}

// typeName returns Go's type string for debugging.
func typeName(v any) string {
	return fmt.Sprintf("%T", v)
}
