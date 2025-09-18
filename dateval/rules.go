package dateval

import "time" // Needed for comparisons

// Rule interface: any rule can validate a Parsed value.
type Rule interface {
	Validate(p Parsed, ctx Context) *ValidationError // Returns nil if OK
	Code() ErrorCode                                 // Returns its primary code
}

// ruleFunc is a helper struct implementing Rule around a function.
type ruleFunc struct {
	code ErrorCode
	fn   func(p Parsed, ctx Context) *ValidationError
}

// Validate calls the internal function.
func (r ruleFunc) Validate(p Parsed, ctx Context) *ValidationError { return r.fn(p, ctx) }

// Code returns the rule’s declared ErrorCode.
func (r ruleFunc) Code() ErrorCode { return r.code }

// NotZero ensures the time is not the Go zero value.
func NotZero() Rule {
	return ruleFunc{
		code: ErrCodeZeroTime,
		fn: func(p Parsed, _ Context) *ValidationError {
			if p.Time.IsZero() {
				return newError(ErrCodeZeroTime, "time is zero", nil)
			}
			return nil
		},
	}
}

// Before checks that the parsed time is strictly before a given time.
func Before(t time.Time) Rule {
	return ruleFunc{
		code: ErrCodeAfterMax, // Use 'after max' code if violation
		fn: func(p Parsed, _ Context) *ValidationError {
			if !p.Time.Before(t) { // If NOT before => error
				return newError(ErrCodeAfterMax, "must be before max", map[string]string{"max": t.Format(time.RFC3339)})
			}
			return nil
		},
	}
}

// After ensures the time is strictly after a given time.
func After(t time.Time) Rule {
	return ruleFunc{
		code: ErrCodeBeforeMin,
		fn: func(p Parsed, _ Context) *ValidationError {
			if !p.Time.After(t) {
				return newError(ErrCodeBeforeMin, "must be after min", map[string]string{"min": t.Format(time.RFC3339)})
			}
			return nil
		},
	}
}

// Between ensures time is >= min and <= max (inclusive).
func Between(min, max time.Time) Rule {
	return ruleFunc{
		code: ErrCodeAfterMax, // Generic code; specific param tells if min or max
		fn: func(p Parsed, _ Context) *ValidationError {
			if p.Time.Before(min) {
				return newError(ErrCodeBeforeMin, "before minimum", map[string]string{"min": min.Format(time.RFC3339)})
			}
			if p.Time.After(max) {
				return newError(ErrCodeAfterMax, "after maximum", map[string]string{"max": max.Format(time.RFC3339)})
			}
			return nil
		},
	}
}

// WithinPast checks that time is not in the future and not older than 'd'.
func WithinPast(d time.Duration) Rule {
	return ruleFunc{
		code: ErrCodeOutOfPastWindow,
		fn: func(p Parsed, ctx Context) *ValidationError {
			cutoff := ctx.Now.Add(-d)                           // Earliest allowed
			if p.Time.After(ctx.Now) || p.Time.Before(cutoff) { // If future OR too old
				return newError(ErrCodeOutOfPastWindow, "not within past window", map[string]string{
					"now":    ctx.Now.Format(time.RFC3339),
					"window": d.String(),
				})
			}
			return nil
		},
	}
}

// WithinNext checks time is not in the past and not beyond ctx.Now + d.
func WithinNext(d time.Duration) Rule {
	return ruleFunc{
		code: ErrCodeOutOfFutureWindow,
		fn: func(p Parsed, ctx Context) *ValidationError {
			upper := ctx.Now.Add(d)                            // Latest allowed
			if p.Time.Before(ctx.Now) || p.Time.After(upper) { // If past OR too far ahead
				return newError(ErrCodeOutOfFutureWindow, "not within future window", map[string]string{
					"now":    ctx.Now.Format(time.RFC3339),
					"window": d.String(),
				})
			}
			return nil
		},
	}
}

// NotWeekend fails if date is Saturday or Sunday.
func NotWeekend() Rule {
	return ruleFunc{
		code: ErrCodeWeekend,
		fn: func(p Parsed, _ Context) *ValidationError {
			wd := p.Time.Weekday()
			if wd == time.Saturday || wd == time.Sunday {
				return newError(ErrCodeWeekend, "falls on weekend", nil)
			}
			return nil
		},
	}
}

// HolidaySet is an interface so users can plug in different sets.
type HolidaySet interface {
	IsHoliday(t time.Time) bool
}

// NotHoliday fails if given date exists in provided HolidaySet.
func NotHoliday(set HolidaySet) Rule {
	return ruleFunc{
		code: ErrCodeHoliday,
		fn: func(p Parsed, _ Context) *ValidationError {
			if set != nil && set.IsHoliday(p.Time) {
				return newError(ErrCodeHoliday, "is holiday", map[string]string{"date": p.Time.Format("2006-01-02")})
			}
			return nil
		},
	}
}
