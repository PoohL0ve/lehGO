/*
* Concurrency Testing
- Requires: Testing for logic AND speed or safety. This evaluates issues
like race conditions, throughput, and timing.
*/
package webcheck

import (
	"maps"
	"testing"
	"time"
)

// ============================================================================
// PART 1: LOGIC VERIFICATION (Unit Test)
// Purpose: Proves WHAT the function does—that every URL is checked, no results
// are lost or overwritten, and the final map matches expected outcomes,
// regardless of which goroutine finishes first.
// ============================================================================

// mockWebsiteChecker is a deterministic test double (stub) that satisfies the
// WebsiteChecker contract without making real, slow, or flaky network calls.
func mockWebsiteChecker(url string) bool {
	return url != "waat://furhurterwe.geds"
}

func TestCheckWebsites(t *testing.T) {
	websites := []string{
		"http://google.com",
		"http://blog.gypsydave5.com",
		"waat://furhurterwe.geds",
	}

	// Expected outcome map—order does not matter in Go maps, which aligns
	// naturally with goroutines finishing in unpredictable order.
	want := map[string]bool{
		"http://google.com":          true,
		"http://blog.gypsydave5.com": true,
		"waat://furhurterwe.geds":    false,
	}

	got := CheckWebsites(mockWebsiteChecker, websites)

	// maps.Equal (standard library since Go 1.21) compares two maps cleanly.
	if !maps.Equal(want, got) {
		t.Fatalf("wanted %v, got %v", want, got)
	}
}

// ============================================================================
// PART 2: SPEED / CONCURRENCY VERIFICATION (Benchmark)
// Purpose: Proves HOW FAST the function runs—specifically that work is
// happening in parallel rather than sequentially.
// ============================================================================

// slowStubWebsiteChecker simulates real-world network latency (20ms per call).
// If 100 URLs run sequentially, total time = ~2,000ms (2,000,000,000 ns).
// If 100 URLs run concurrently, total time should be closer to ~20ms.
func slowStubWebsiteChecker(_ string) bool {
	time.Sleep(20 * time.Millisecond)
	return true
}

func BenchmarkCheckWebsites(b *testing.B) {
	// Build a slice of 100 dummy URLs to amplify the difference between
	// sequential execution and concurrent execution.
	// With b.Loop(), this setup runs ONCE and is excluded from timing automatically.
	urls := make([]string, 100)
	for i := range urls {
		urls[i] = "a url"
	}

	// b.Loop() automatically resets the timer on its first iteration, prevents
	// compiler optimizations from eliminating CheckWebsites, and stops once
	// enough iterations have run for a stable measurement.
	for b.Loop() {
		CheckWebsites(slowStubWebsiteChecker, urls)
	}
}

// use go test -race to test for race conditions
