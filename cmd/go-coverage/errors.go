package main

// CheckFailedError indicates thresholds were not met (exit code 1).
// The report has already been printed — no additional message needed on stderr.
type CheckFailedError struct{}

func (e *CheckFailedError) Error() string {
	return "coverage check failed: one or more thresholds not met"
}
