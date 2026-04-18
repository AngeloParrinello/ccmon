package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	internalcli "github.com/AngeloParrinello/ccmon/internal/cli"
	"github.com/AngeloParrinello/ccmon/internal/discovery"
	"github.com/AngeloParrinello/ccmon/internal/display"
	"github.com/AngeloParrinello/ccmon/internal/model"
	"github.com/AngeloParrinello/ccmon/internal/parser"
	"github.com/AngeloParrinello/ccmon/internal/pricing"
	"github.com/AngeloParrinello/ccmon/internal/quota"
	"github.com/AngeloParrinello/ccmon/internal/session"
	"github.com/joho/godotenv"
)

const version = "dev"

func main() {
	err := godotenv.Load()
	if err != nil {
		return
	}

	levelVar := &slog.LevelVar{}

	if lvl := os.Getenv("LOG_LEVEL"); lvl != "" {
		var l slog.Level
		if err := l.UnmarshalText([]byte(lvl)); err != nil {
			slog.Warn("invalid LOG_LEVEL, defaulting to INFO", "value", lvl)
		}
		levelVar.Set(l)
	}

	logHandler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: levelVar,
	})
	slog.SetDefault(slog.New(logHandler))

	err = internalcli.Execute(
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
		slog.Error("fatal error", "err", err)
		os.Exit(1)
	}
}

func runWithConfig(cfg internalcli.Config) error {
	switch cfg.View {
	case internalcli.ViewSession:
		return runSessionView()

	case internalcli.ViewDaily:
		return runDailyView()

	case internalcli.ViewQuota:
		return runQuotaView()

	default:
		return fmt.Errorf("unsupported view: %s", cfg.View)
	}
}

func runQuotaView() error {
	token, err := quota.GetToken()
	if err != nil {
		return err
	}
	usage, err := quota.Fetch(token)
	if err != nil {
		return err
	}
	display.PrintQuotaSummary(os.Stdout, usage)
	return nil
}

func runSessionView() error {
	paths, err := discovery.FindJSONLFiles()
	if err != nil {
		return err
	}

	entries, err := parser.AggregateAllFiles(paths, time.Now().Add(-24*time.Hour))
	if err != nil {
		return err
	}

	sessions := session.GroupIntoSessions(entries)
	session.MarkActiveSession(sessions, time.Now())

	for _, s := range sessions {
		if s.IsGap {
			continue
		}
		display.PrintSessionSummary(os.Stdout, s)
		fmt.Fprintln(os.Stdout)
	}
	return nil
}

func runDailyView() error {
	paths, err := discovery.FindJSONLFiles()
	if err != nil {
		return err
	}

	entries, err := parser.AggregateAllFiles(paths, time.Now().Add(-24*time.Hour))
	if err != nil {
		return err
	}

	// TODO: use Model across all the codebase instead of strongly-typed model names.
	stats := make(map[string]display.ModelStats)
	for _, e := range entries {
		m := model.NormalizeModelName(e.Message.Model)
		if m == model.UnknownModel {
			continue
		}
		name := m.String()
		s := stats[name]
		s.InputTokens += e.Message.Usage.InputTokens
		s.OutputTokens += e.Message.Usage.OutputTokens
		s.CacheCreationTokens += e.Message.Usage.CacheCreationInputTokens
		s.CacheReadTokens += e.Message.Usage.CacheReadInputTokens
		s.Cost += pricing.CalculateCost(e.Message.Usage, name)
		stats[name] = s
	}

	display.PrintDailySummary(os.Stdout, stats)
	return nil
}
