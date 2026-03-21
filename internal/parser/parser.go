package parser

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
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
				fmt.Println("Warning: last line does not end with a newline character")
				fmt.Print(textLine) // Print last line if not empty
			}
			break
		}

		if err != nil {
			return nil, err
		}

		if strings.TrimSpace(textLine) == "" {
			fmt.Println("Warning: empty line")
			continue // Skip empty lines
		}

		entry, err := ParseSingleJSONLine(textLine)
		if err != nil {
			continue // silently skip bad lines
		}

		if entry == nil {
			fmt.Println("Warning: empty entry")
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

	if entry.Message == nil {
		fmt.Println("Warning: missing message")
		return nil, nil
	}

	if entry.Message.Role != "assistant" {
		fmt.Println("Warning: skipping entry with role:", entry.Message.Role)
		return nil, nil
	}

	return &entry, nil
}
