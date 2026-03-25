package main

import (
	"context"
	"fmt"
	"log"
	"os"

	internalcli "github.com/AngeloParrinello/ccmon/internal/cli"
)

const version = "dev"

func main() {
	err := internalcli.Execute(
		// For a CLI it's fine (it never times out or cancels)
		// If in future we add file I/O, network calls, or long-running operations
		// we might want to change this
		context.Background(),
		os.Args,
		version,
		os.Stdout,
		os.Stderr,
		runWithConfig,
	)
	if err != nil {
		log.Fatalf("error: %v", err)
	}
}

// Right now this just prints the selected view, but in future it will call the appropriate view handler
// discover JSONL files, parse entries and pass the result to the display layer
func runWithConfig(cfg internalcli.Config) error {
	switch cfg.View {
	case internalcli.ViewDaily:
		_, _ = fmt.Fprintln(os.Stdout, "daily view selected")
		return nil
	default:
		return fmt.Errorf("unsupported view: %s", cfg.View)
	}
}
