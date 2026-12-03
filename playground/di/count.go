package di

import (
	"fmt"
	"io"
	"time"
)

const (
	FinalWord  = "GO!"
	StartCount = 3
)

// Sleeper abstracts time delays so tests don't have to wait in real time.
type Sleeper interface {
	Sleep()
}

// ConfigurableSleeper lets callers choose both the sleep duration and the underlying sleep function.
type ConfigurableSleeper struct {
	duration time.Duration
	sleep    func(time.Duration) // First-class function type matching time.Sleep's signature
}

// NewConfigurableSleeper constructs a ConfigurableSleeper with the given duration and sleep function.
func NewConfigurableSleeper(duration time.Duration, sleep func(time.Duration)) *ConfigurableSleeper {
	return &ConfigurableSleeper{
		duration: duration,
		sleep:    sleep,
	}
}

// Sleep satisfies the Sleeper interface by calling the injected sleep function with the configured duration.
func (c *ConfigurableSleeper) Sleep() {
	c.sleep(c.duration)
}

// CountDown remains completely untouched because it relies on the Sleeper interface.
func CountDown(out io.Writer, sleeper Sleeper) {
	for i := range StartCount {
		fmt.Fprintln(out, StartCount-i)
		sleeper.Sleep()
	}
	fmt.Fprint(out, FinalWord)
}
