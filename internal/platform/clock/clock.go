package clock

import "time"

// Clock abstracts time access to keep business logic testable.
type Clock interface {
	Now() time.Time
}

// SystemClock reads time from the local system clock.
type SystemClock struct{}

// Now returns current timestamp.
func (SystemClock) Now() time.Time {
	return time.Now()
}
