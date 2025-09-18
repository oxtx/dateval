package dateval

import "time" // Needed for time.Time

// simpleHolidaySet is a basic in-memory set of YYYY-MM-DD strings.
type simpleHolidaySet struct {
	days map[string]struct{} // Map for O(1) lookups; empty struct uses zero bytes
}

// IsHoliday implements the HolidaySet interface.
func (s simpleHolidaySet) IsHoliday(t time.Time) bool {
	k := t.Format("2006-01-02") // Format date as key
	_, ok := s.days[k]          // Check presence
	return ok
}

// StaticHolidays creates a HolidaySet from a list of dates.
func StaticHolidays(dates ...time.Time) HolidaySet {
	m := make(map[string]struct{}, len(dates)) // Pre-size map
	for _, d := range dates {
		m[d.Format("2006-01-02")] = struct{}{} // Insert key
	}
	return simpleHolidaySet{days: m}
}
