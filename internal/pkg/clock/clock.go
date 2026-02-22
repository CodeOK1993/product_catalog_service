package clock

import "time"

// Clock is an interface for getting current time
type Clock interface {
	Now() time.Time
}

// RealClock returns actual current time (used in production)
type RealClock struct{}

func NewRealClock() *RealClock {
	return &RealClock{}
}

func (c *RealClock) Now() time.Time {
	return time.Now()
}

// MockClock returns fixed time (used in tests)
type MockClock struct {
	fixed time.Time
}

func NewMockClock(t time.Time) *MockClock {
	return &MockClock{fixed: t}
}

func (c *MockClock) Now() time.Time {
	return c.fixed
}
