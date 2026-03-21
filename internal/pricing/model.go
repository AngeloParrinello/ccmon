package pricing

import (
	"fmt"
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

func ModelNameNormalized(name string) ModelName {
	lowerName := strings.ToLower(name)

	switch {
	case strings.Contains(lowerName, "opus"):
		return Opus
	case strings.Contains(lowerName, "sonnet"):
		return Sonnet
	case strings.Contains(lowerName, "haiku"):
		return Haiku
	default:
		fmt.Println("Warning: unknown model name:", name, "defaulting to UnknownModel")
		return UnknownModel
	}
}
