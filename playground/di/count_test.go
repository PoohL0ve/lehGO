package di

import (
	"bytes"
	"slices"
	"testing"
	"time"
)

const (
	write = "write"
	sleep = "sleep"
)

// SpySleeper only tracks how many times Sleep() was called.
type SpySleeper struct {
	Calls int
}

func (s *SpySleeper) Sleep() {
	s.Calls++
}

// SpyCountdownOperations implements BOTH Sleeper and io.Writer.
// Passing it as both arguments lets us record the exact interleaving order of writes and sleeps.
type SpyCountdownOperations struct {
	Calls []string
}

func (s *SpyCountdownOperations) Sleep() {
	s.Calls = append(s.Calls, sleep)
}

func (s *SpyCountdownOperations) Write(p []byte) (n int, err error) {
	s.Calls = append(s.Calls, write)
	return len(p), nil // Always return len(p) to properly satisfy the io.Writer contract
}

func TestCountDown(t *testing.T) {
	// Subtest 1: Verifies the text output and total sleep count
	t.Run("prints 3 to GO! and sleeps 3 times", func(t *testing.T) {
		buffer := &bytes.Buffer{}
		spySleeper := &SpySleeper{}

		CountDown(buffer, spySleeper)

		got := buffer.String()
		want := "3\n2\n1\nGO!"

		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}

		if spySleeper.Calls != 3 {
			t.Errorf("not enough calls to sleeper: got %d, want 3", spySleeper.Calls)
		}
	})

	// Subtest 2: Verifies that writes and sleeps happen in the right alternating order
	t.Run("sleep before every print", func(t *testing.T) {
		spySleepPrinter := &SpyCountdownOperations{}

		// Pass the same spy as both the io.Writer and the Sleeper
		CountDown(spySleepPrinter, spySleepPrinter)

		want := []string{
			write, // 3\n
			sleep,
			write, // 2\n
			sleep,
			write, // 1\n
			sleep,
			write, // GO!
		}

		// slices.Equal is type-safe and faster than reflect.DeepEqual
		if !slices.Equal(want, spySleepPrinter.Calls) {
			t.Errorf("wanted calls %v, got %v", want, spySleepPrinter.Calls)
		}
	})
}

// SpyTime records the duration passed into its SetDurationSlept method.
type SpyTime struct {
	durationSlept time.Duration
}

// SetDurationSlept matches the func(time.Duration) signature required by ConfigurableSleeper.
func (s *SpyTime) SetDurationSlept(duration time.Duration) {
	s.durationSlept = duration
}

func TestConfigurableSleeper(t *testing.T) {
	sleepTime := 5 * time.Second

	spyTime := &SpyTime{}
	// Inject spyTime.SetDurationSlept (a method value!) in place of time.Sleep
	sleeper := NewConfigurableSleeper(sleepTime, spyTime.SetDurationSlept)
	sleeper.Sleep()

	if spyTime.durationSlept != sleepTime {
		t.Errorf("should have slept for %v but slept for %v", sleepTime, spyTime.durationSlept)
	}
}
