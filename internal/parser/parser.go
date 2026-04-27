package parser

import (
	"bufio"
	"encoding/json"
	"io"
	"log/slog"
	"os"
	"strings"
	"time"
)

func ParseJsonlFile(path string, hoursBack time.Time) ([]*RawEntry, error) {
	var entries []*RawEntry

	fileHandle, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer fileHandle.Close()

	scanner := bufio.NewReader(fileHandle)

	for {
		textLine, err := scanner.ReadString('\n')
		if err == io.EOF {
			if len(textLine) != 0 {
				slog.Debug("last line does not end with a newline character",
					"line", textLine)
			}
			break
		}

		if err != nil {
			return nil, err
		}

		if strings.TrimSpace(textLine) == "" {
			continue // Skip empty lines
		}

		entry, err := ParseSingleJSONLine(textLine)
		if err != nil {
			continue // silently skip bad lines
		}

		if entry == nil {
			continue
		}

		if entry.Timestamp.After(hoursBack) {
			entries = append(entries, entry)
		}
	}
	return entries, nil
}

func ParseSingleJSONLine(line string) (*RawEntry, error) {
	var entry RawEntry
	err := json.Unmarshal([]byte(line), &entry)
	if err != nil {
		return nil, err
	}

	// If the message is missing, skip this entry
	if entry.Message == nil {
		return nil, nil
	}

	// If the message's role is not assistant, skip this entry
	if entry.Message.Role != "assistant" {
		return nil, nil
	}

	return &entry, nil
}
