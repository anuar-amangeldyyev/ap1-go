// Package loan contains rules for borrowing books.
package loan

// MaxDays is the longest loan period allowed.
const MaxDays = 30

// ValidatePeriod reports whether a loan period in days is valid and returns a message explaining the result.
func ValidatePeriod(days int) (bool, string) {
	if days < 0 {
		return false, "Period cannot be negative"
	}
	if days == 0 {
		return false, "period must be at least 1 day"
	}
	if days > MaxDays {
		return false, "period exceeds maximum allowed"
	}
	return true, "ok"
}
