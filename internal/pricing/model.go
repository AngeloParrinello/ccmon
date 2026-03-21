package pricing

import (
	"errors"
	"strings"
)

func ModelNameNormalized(name string) (string, error) {
	lowerName := strings.ToLower(name)

	switch {
	case strings.Contains(lowerName, "opus"):
		return "opus", nil
	case strings.Contains(lowerName, "sonnet"):
		return "sonnet", nil
	case strings.Contains(lowerName, "haiku"):
		return "haiku", nil
	default:
		return "", errors.New("invalid model name")
	}
}
