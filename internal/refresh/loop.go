package refresh

import (
	"context"
	"fmt"
	"io"
	"time"
)

// Data holds the result of one load cycle.
// Payload carries view-specific data; callers type-assert as needed.
type Data struct {
	Payload  any
	LoadedAt time.Time
	Err      error
}

// LoadFn fetches and processes the latest data.
type LoadFn func() Data

// RenderFn renders data to the terminal.
// isRefreshing is true when a background reload is already in flight.
type RenderFn func(w io.Writer, data Data, isRefreshing bool)

// Run starts the data refresh loop:
//   - Clears the screen and shows "Loading..." until first data arrives.
//   - Re-loads data every interval in a background goroutine.
//   - Calls render after each completed load.
//   - Returns when ctx is canceled.
//
// Data loading and rendering are decoupled: a slow load never blocks
// the render path; the UI re-renders with the previous data + a
// "(refreshing...)" hint (in the footer) while a new load is in flight.
func Run(
	ctx context.Context,
	w io.Writer,
	interval time.Duration,
	load LoadFn,
	render RenderFn,
) {
	dataCh := make(chan Data, 1)
	inFlight := false

	loadData := func() {
		if inFlight {
			// Skip if already loading
			return
		}
		inFlight = true
		// Start a new goroutine for loading data, so we don't block the main loop.
		go func() { dataCh <- load() }()
	}

	clearScreen(w)
	fmt.Fprintln(w, "Loading usage data...")
	loadData()

	var last Data

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		// Waits on multiple channels at once. Whichever is ready first executes.
		select {
		// Polling data
		case d := <-dataCh:
			// Mark that data has finished loading
			inFlight = false
			// Store the received data
			last = d
			clearScreen(w)
			render(w, last, false)

		// Scheduled refresh
		case <-ticker.C:
			// We start a new load, but only if one isn't already in flight.
			loadData()
			clearScreen(w)
			render(w, last, true)

		// Gracefully shuts down when the context ends
		case <-ctx.Done():
			clearScreen(w)
			return
		}
	}
}

func clearScreen(w io.Writer) {
	fmt.Fprint(w, "\033[2J\033[H")
}
