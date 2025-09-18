package dateval // Declares this file is part of package "dateval"

import "fmt" // Import fmt for formatting strings

// ErrorCode is a custom type (string underneath) for structured codes.
type ErrorCode string

// List of constants (typed as ErrorCode) to classify error kinds.
const (
	ErrCodeParseFailure      ErrorCode = "date.parse_failure"        // Parsing failed
	ErrCodeZeroTime          ErrorCode = "date.zero_time"            // Time is the zero value
	ErrCodeBeforeMin         ErrorCode = "date.before_min"           // Earlier than allowed
	ErrCodeAfterMax          ErrorCode = "date.after_max"            // Later than allowed
	ErrCodeOutOfPastWindow   ErrorCode = "date.out_of_past_window"   // Not inside allowed past range
	ErrCodeOutOfFutureWindow ErrorCode = "date.out_of_future_window" // Not inside allowed future range
	ErrCodeWeekend           ErrorCode = "date.weekend"              // Falls on weekend
	ErrCodeHoliday           ErrorCode = "date.holiday"              // Is a holiday
)

// ValidationError represents one validation problem.
type ValidationError struct {
	Code    ErrorCode         // Machine-friendly error code
	Message string            // Human message (optional)
	Params  map[string]string // Extra data (e.g. min, max) useful for clients
}

// Error implements the error interface so ValidationError can behave like a normal error.
func (e ValidationError) Error() string {
	if e.Message != "" { // If we have a custom message
		return e.Message // Return it
	}
	return fmt.Sprintf("validation error: %s", e.Code) // Fallback
}

// newError is a helper to build a pointer to ValidationError.
func newError(code ErrorCode, msg string, params map[string]string) *ValidationError {
	return &ValidationError{Code: code, Message: msg, Params: params}
}
