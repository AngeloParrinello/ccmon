package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	internalcli "github.com/AngeloParrinello/ccmon/internal/cli"
	"github.com/AngeloParrinello/ccmon/internal/discovery"
	"github.com/AngeloParrinello/ccmon/internal/display"
	"github.com/AngeloParrinello/ccmon/internal/model"
	"github.com/AngeloParrinello/ccmon/internal/parser"
	"github.com/AngeloParrinello/ccmon/internal/pricing"
	"github.com/AngeloParrinello/ccmon/internal/quota"
	"github.com/AngeloParrinello/ccmon/internal/refresh"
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

	pricing.LoadPrices()

	err = internalcli.Execute(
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
	ctx, cancel := signal.NotifyContext(
		context.Background(), os.Interrupt, syscall.SIGTERM,
	)
	defer cancel()

	interval := time.Duration(cfg.RefreshRate) * time.Second

	switch cfg.View {
	case internalcli.ViewSession:
		refresh.Run(ctx, os.Stdout, interval, loadSessionData, renderSessionView)

	case internalcli.ViewDaily:
		refresh.Run(ctx, os.Stdout, interval, loadDailyData, renderDailyView)

	case internalcli.ViewQuota:
		refresh.Run(ctx, os.Stdout, interval, loadQuotaData, renderQuotaView)

	default:
		return fmt.Errorf("unsupported view: %s", cfg.View)
	}
	return nil
}

func loadSessionData() refresh.Data {
	paths, err := discovery.FindJSONLFiles()
	if err != nil {
		return refresh.Data{Err: err, LoadedAt: time.Now()}
	}

	entries, err := parser.AggregateAllFiles(paths, time.Now().Add(-24*time.Hour))
	if err != nil {
		return refresh.Data{Err: err, LoadedAt: time.Now()}
	}

	now := time.Now()
	sessions := session.GroupIntoSessions(entries)
	session.MarkActiveSession(sessions, now)

	return refresh.Data{Payload: sessions, LoadedAt: now}
}

func renderSessionView(w io.Writer, d refresh.Data, isRefreshing bool) {
	if d.Err != nil {
		fmt.Fprintf(w, "Error loading data: %v\n", d.Err)
		renderFooter(w, d.LoadedAt, isRefreshing)
		return
	}

	sessions, _ := d.Payload.([]*session.Session)
	if len(sessions) == 0 {
		fmt.Fprintln(w, "No Claude Code usage data found.")
		fmt.Fprintln(w, "Expected data in ~/.claude/projects/")
		renderFooter(w, d.LoadedAt, isRefreshing)
		return
	}

	for _, s := range sessions {
		if s.IsGap {
			continue
		}
		display.PrintSessionSummary(w, s)
		fmt.Fprintln(w)
	}

	renderFooter(w, d.LoadedAt, isRefreshing)
}

type dailyStats = map[string]display.ModelStats

func loadDailyData() refresh.Data {
	paths, err := discovery.FindJSONLFiles()
	if err != nil {
		return refresh.Data{Err: err, LoadedAt: time.Now()}
	}

	entries, err := parser.AggregateAllFiles(paths, time.Now().Add(-24*time.Hour))
	if err != nil {
		return refresh.Data{Err: err, LoadedAt: time.Now()}
	}

	stats := make(dailyStats)
	for _, e := range entries {
		if e.Message == nil || e.Message.Usage == nil {
			continue
		}
		name := model.NormalizeModelName(e.Message.Model).String()
		s := stats[name]
		s.InputTokens += e.Message.Usage.InputTokens
		s.OutputTokens += e.Message.Usage.OutputTokens
		s.CacheCreationTokens += e.Message.Usage.CacheCreationInputTokens
		s.CacheReadTokens += e.Message.Usage.CacheReadInputTokens
		s.Cost += pricing.CalculateCost(e.Message.Usage, e.Message.Model)
		stats[name] = s
	}

	return refresh.Data{Payload: stats, LoadedAt: time.Now()}
}

func renderDailyView(w io.Writer, d refresh.Data, isRefreshing bool) {
	if d.Err != nil {
		fmt.Fprintf(w, "Error loading data: %v\n", d.Err)
		renderFooter(w, d.LoadedAt, isRefreshing)
		return
	}

	stats, _ := d.Payload.(dailyStats)
	display.PrintDailySummary(w, stats)
	renderFooter(w, d.LoadedAt, isRefreshing)
}

func loadQuotaData() refresh.Data {
	token, err := quota.GetToken()
	if err != nil {
		return refresh.Data{Err: err, LoadedAt: time.Now()}
	}

	usage, err := quota.Fetch(token)
	if err != nil {
		return refresh.Data{Err: err, LoadedAt: time.Now()}
	}

	return refresh.Data{Payload: usage, LoadedAt: time.Now()}
}

func renderQuotaView(w io.Writer, d refresh.Data, isRefreshing bool) {
	if d.Err != nil {
		fmt.Fprintf(w, "Error loading data: %v\n", d.Err)
		renderFooter(w, d.LoadedAt, isRefreshing)
		return
	}

	usage, _ := d.Payload.(*quota.UsageResponse)
	display.PrintQuotaSummary(w, usage)
	renderFooter(w, d.LoadedAt, isRefreshing)
}

func renderFooter(w io.Writer, loadedAt time.Time, isRefreshing bool) {
	var hint string
	if isRefreshing {
		hint = " (refreshing...)"
	}
	fmt.Fprintf(w, "\nLast updated: %s%s\n", loadedAt.Format("15:04:05"), hint)
	fmt.Fprintln(w, "Press Ctrl+C to quit")
}
