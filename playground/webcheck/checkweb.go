package webcheck

// Defines the shape or contract of the dependency
// Any function that matches its signature can be accepted by the
// main function
type WebsiteChecker func(string) bool

// Internal datastructure to aid with channels by bundling
// the URL string and check outcome
type result struct {
	url   string
	check bool
}

func CheckWebsites(wc WebsiteChecker, urls []string) map[string]bool {
	// Define the map and channel structures
	resultChannel := make(chan result)
	finalResult := make(map[string]bool)

	// Iterate through each url and test them
	// Add the results to the channel
	for _, item := range urls {
		go func() {
			resultChannel <- result{item, wc(item)}
		}()
	}

	// Add results of the check to the map
	for i := 0; i < len(urls); i++ {
		r := <-resultChannel
		finalResult[r.url] = r.check
	}

	return finalResult
}
