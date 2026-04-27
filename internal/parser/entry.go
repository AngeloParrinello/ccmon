package parser

import "time"

type RawEntry struct {
	UUID       string    `json:"uuid"`
	ParentUUID string    `json:"parentUuid"`
	SessionID  string    `json:"sessionId"`
	Timestamp  time.Time `json:"timestamp"` // ISO 8601 format (with Z suffix)
	Message    *Message  `json:"message"`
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
