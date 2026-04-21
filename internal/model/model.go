package model

import (
	"log/slog"
	"strings"
)

type Model int

const (
	UnknownModel Model = iota

	Opus

	Sonnet

	Haiku
)

func (m Model) String() string {
	switch m {
	case Opus:
		return "Opus"

	case Sonnet:
		return "Sonnet"

	case Haiku:
		return "Haiku"

	default:
		return "Sonnet"
	}
}

func NormalizeModelName(name string) Model {
	lowerName := strings.ToLower(name)

	switch {
	case strings.Contains(lowerName, "opus"):
		return Opus

	case strings.Contains(lowerName, "sonnet"):
		return Sonnet

	case strings.Contains(lowerName, "haiku"):
		return Haiku

	default:
		slog.Warn("unknown model name, default to sonnet", "model", name)
		return Sonnet
	}
}
