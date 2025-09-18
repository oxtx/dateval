package dateval

import (
	"testing" // Provides testing tools
	"time"    // For fixed timestamps
)

// TestWithinPast ensures the WithinPast rule works correctly.
func TestWithinPast(t *testing.T) {
	now := time.Date(2025, 2, 1, 10, 0, 0, 0, time.UTC) // Fixed "current" time
	v := Builder().
		Rules(WithinPast(48 * time.Hour)). // Only past 48 hours allowed
		Options(WithNow(now)).             // Inject deterministic now
		Compile()

	pass := now.Add(-24 * time.Hour) // 24 hours ago => should pass
	fail := now.Add(-72 * time.Hour) // 72 hours ago => should fail

	if r := v.Validate(pass); !r.OK() {
		t.Fatalf("expected pass: %+v", r.Errors)
	}
	if r := v.Validate(fail); r.OK() {
		t.Fatalf("expected failure")
	}
}

// TestBetween verifies the Between rule for inclusive range.
func TestBetween(t *testing.T) {
	min := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	max := time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC)
	v := Builder().Rules(Between(min, max)).Compile()
	if !v.Validate("2025-06-10").OK() { // Inside range
		t.Fatal("expected inside range")
	}
	if v.Validate("2024-12-31").OK() { // Before range
		t.Fatal("expected below range failure")
	}
}
