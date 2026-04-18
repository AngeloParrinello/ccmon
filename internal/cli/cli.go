package cli

import (
	"context"
	"fmt"
	"io"
	"strings"

	urfavecli "github.com/urfave/cli/v3"
)

const (
	ViewDaily   = "daily"
	ViewSession = "session"
	ViewQuota   = "quota"
)

func getAllowedViews() []string {
	return []string{ViewDaily, ViewSession, ViewQuota}
}

// Config stores parsed CLI options.
type Config struct {
	View        string
	ShowVersion bool
}

// Execute parses arguments and runs the selected view handler.
func Execute(
	ctx context.Context,
	args []string,
	version string,
	stdout io.Writer,
	stderr io.Writer,
	run func(Config) error,
) error {
	cmd := NewCommand(version, stdout, stderr, run)
	err := cmd.Run(ctx, args)
	if err == nil {
		return nil
	}
	if strings.Contains(err.Error(), "flag provided but not defined") {
		return fmt.Errorf("unknown flag: %w. Run 'ccmon --help' for usage", err)
	}
	return err
}

// NewCommand builds the ccmon command and its flags.
func NewCommand(
	version string,
	stdout io.Writer,
	stderr io.Writer,
	run func(Config) error,
) *urfavecli.Command {
	return &urfavecli.Command{
		Name:      "ccmon",
		Usage:     "Show Claude token usage summaries",
		Version:   version,
		Writer:    stdout,
		ErrWriter: stderr,
		Flags: []urfavecli.Flag{
			&urfavecli.BoolFlag{
				Name:  "version",
				Usage: "print version string",
			},
			&urfavecli.StringFlag{
				Name:  "view",
				Value: ViewSession,
				Usage: "select view mode (supported: session, daily, quota)",
			},
		},
		Action: func(ctx context.Context, cmd *urfavecli.Command) error {
			cfg := Config{
				ShowVersion: cmd.Bool("version"),
				View:        cmd.String("view"),
			}

			if cfg.ShowVersion {
				_, _ = fmt.Fprintln(stdout, version)
				return nil
			}

			if err := validateView(cfg.View); err != nil {
				return err
			}

			return run(cfg)
		},
	}
}

func validateView(view string) error {
	allowedViews := getAllowedViews()

	for _, allowedView := range allowedViews {
		if view == allowedView {
			return nil
		}
	}

	return fmt.Errorf("unknown view: %s", view)
}
