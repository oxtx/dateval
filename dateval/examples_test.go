package dateval // Tests in same package

import (
	"fmt"     // For printing in example
	"testing" // Testing framework
	"time"    // For constructing fixed times
)

// Example_basic is a Go example function; its output is checked by 'go test'.
func Example_basic() {
	v := Builder(). // Start a builder
			Rules(NotZero(), // Add rule: must not be zero time
			WithinPast(30*24*time.Hour), // Must be within past 30 days
		).
		Options(WithNow(time.Date(2025, 2, 1, 12, 0, 0, 0, time.UTC))). // Inject fixed current time
		Compile()                                                       // Build the validator

	res := v.Validate("2025-01-15") // Validate an input string
	fmt.Println("ok:", res.OK())    // Print whether it passed
	// Output: ok: true               // Expected output comment (verified by go test)
}

// TestWeekendRule demonstrates a failing weekend rule test.
func TestWeekendRule(t *testing.T) {
	v := Builder().Rules(NotWeekend()).Compile()
	res := v.Validate("2025-02-15") // 2025-02-15 is a Saturday
	if res.OK() {                   // We expect an error
		t.Fatalf("expected weekend error")
	}
}
