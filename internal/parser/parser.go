package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

type RawEntry struct {
	UUID       string   `json:"uuid"`
	ParentUUID string   `json:"parentUuid"`
	SessionID  string   `json:"sessionId"`
	Timestamp  string   `json:"timestamp"` // ISO 8601 format (with Z suffix)
	Message    *Message `json:"message"`
}

type Message struct {
	ID    string `json:"id"`
	Role  string `json:"role"`
	Usage *Usage `json:"usage"`
	Model string `json:"model"`
}

type Usage struct {
	InputTokens              int `json:"input_tokens"`
	OutputTokens             int `json:"output_tokens"`
	CacheCreationInputTokens int `json:"cache_creation_input_tokens"`
	CacheReadInputTokens     int `json:"cache_read_input_tokens"`
}

func ParseJsonlFile(path string) ([]*RawEntry, error) {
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

		if strings.TrimSpace(textLine) == "" {
			continue // Skip empty lines
		}

		if err != nil {
			return nil, err
		}
		fmt.Print(textLine)
	}

	return nil, nil
}

func ParseSingleJSONLine(line string) (*RawEntry, error) {
	var entry RawEntry
	err := json.Unmarshal([]byte(line), &entry)
	if err != nil {
		return nil, err
	}

	if entry.Message == nil {
		return nil, fmt.Errorf("message is empty")
	}

	if entry.Message.Role != "assistant" {
		return nil, fmt.Errorf("skipping entry with role: %s", entry.Message.Role)
	}

	return &entry, nil
}

func main() {
	entries, err := ParseJsonlFile("???")
	if err != nil {
		fmt.Printf("Error parsing JSONL file: %v\n", err)
		return
	}

	for _, entry := range entries {
		fmt.Printf("Parsed entry: %+v\n", entry)
	}
}
