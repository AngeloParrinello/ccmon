package refresh_test

import (
	"context"
	"io"
	"testing"
	"time"

	"github.com/AngeloParrinello/ccmon/internal/refresh"
	"github.com/AngeloParrinello/ccmon/internal/session"
)

func TestRun_StopsOnContextCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())

	load := func() refresh.Data {
		return refresh.Data{Payload: nil, LoadedAt: time.Now()}
	}
	render := func(_ io.Writer, _ refresh.Data, _ bool) {}

	done := make(chan struct{})
	go func() {
		refresh.Run(ctx, io.Discard, 10*time.Second, load, render)
		// Closes the goroutine
		close(done)
	}()

	// Broadcast a cancellation signal to all the goroutines within that context
	cancel()

	select {
	case <-done:
		// clean exit
	case <-time.After(500 * time.Millisecond):
		t.Fatal("Run did not stop after context cancel")
	}
}

func TestRun_TickerTriggersReload(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	secondLoad := make(chan struct{})
	first := true

	load := func() refresh.Data {
		if !first {
			select {
			case secondLoad <- struct{}{}:
				// signal that the second load was triggered
				// pass
			default:
			}
		}
		first = false
		return refresh.Data{Payload: []*session.Session{}, LoadedAt: time.Now()}
	}
	render := func(_ io.Writer, _ refresh.Data, _ bool) {}

	go refresh.Run(ctx, io.Discard, 50*time.Millisecond, load, render)

	select {
	case <-secondLoad:
		// ticker triggered a second load — pass
	case <-ctx.Done():
		t.Fatal("ticker did not trigger a second load within timeout")
	}
}
