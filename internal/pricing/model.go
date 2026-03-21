package pricing

import (
	"errors"
	"strings"
)

type ModelName int

const (
	UnknownModel ModelName = iota
	Opus
	Sonnet
	Haiku
)

func (m ModelName) String() string {
	switch m {
	case Opus:
		return "Opus"
	case Sonnet:
		return "Sonnet"
	case Haiku:
		return "Haiku"
	default:
		return "Unknown"
	}
}

func ModelNameNormalized(name string) (ModelName, error) {
	lowerName := strings.ToLower(name)

	switch {
	case strings.Contains(lowerName, "opus"):
		return Opus, nil
	case strings.Contains(lowerName, "sonnet"):
		return Sonnet, nil
	case strings.Contains(lowerName, "haiku"):
		return Haiku, nil
	default:
		return UnknownModel, errors.New("unknown model name: " + name)
	}
}
