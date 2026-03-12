package main

import (
	"encoding/json"
	"fmt"
	"log"
)

// TODO: do we need to parse also the other fields?
type RawEntry struct {
	UUID              string   `json:"uuid"`
	ParentUUID        string   `json:"parentUuid"`
	SessionID         string   `json:"sessionId"`
	Timestamp         string   `json:"timestamp"` // TODO: how to parse it?
	IsSideChain       bool     `json:"isSidechain"`
	IsApiErrorMessage bool     `json:"isApiErrorMessage"`
	Message           *Message `json:"message"`
}

type Message struct {
	Role  string `json:"role"`
	Usage *Usage `json:"usage"`
	Model string `json:"model"`
}

type Usage struct {
	InputTokens              int `json:"inputTokens"`
	OutputTokens             int `json:"outputTokens"`
	CacheCreationInputTokens int `json:"cache_creation_input_tokens"`
	CacheReadInputTokens     int `json:"cache_read_input_tokens"`
}

func (u Usage) TotalTokens() int {
	return u.InputTokens + u.OutputTokens + u.CacheCreationInputTokens + u.CacheReadInputTokens
}

func main() {
	jsonData := `{"parentUuid":"8f7fd400-905b-4d18-a9ef-b050b5a92ddc","userType":"external","cwd":"/Users/angelo.parrinello/Downloads/Lab 9 Property Tests","sessionId":"b3cebb0f-e3fe-46cb-8487-3387a9193ac4","version":"2.1.70","gitBranch":"HEAD","message":{"model":"claude-sonnet-4-6","id":"msg_019Pd6q27GGEcmHyuiCMCTYw","type":"message","role":"assistant","content":[{"type":"tool_use","id":"toolu_01KaqBL2iKdcMx4rvLdWyzwT","name":"ToolSearch","input":{"query":"select:Glob,Read,Bash","max_results":3},"caller":{"type":"direct"}}],"stop_reason":null,"stop_sequence":null,"usage":{"input_tokens":3,"cache_creation_input_tokens":6665,"cache_read_input_tokens":0,"cache_creation":{"ephemeral_5m_input_tokens":0,"ephemeral_1h_input_tokens":6665},"output_tokens":7,"service_tier":"standard","inference_geo":"not_available"}},"requestId":"req_011CYmbTfUx59AZegh25r6Br","type":"assistant","uuid":"2819070c-ec1d-46b6-b12b-9104387d624c","timestamp":"2026-03-06T09:32:17.225Z"}`
	var entry RawEntry
	err := json.Unmarshal([]byte(jsonData), &entry)
	if err != nil {
		log.Fatalf("Error parsing JSON: %v", err)
	}

	fmt.Printf("Parsed Entry:\nUUID: %s\nParent UUID: %s\nSession ID: %s\nTimestamp: %s\nIs Side Chain: %t\nIs API Error Message: %t\n",
		entry.UUID, entry.ParentUUID, entry.SessionID, entry.Timestamp, entry.IsSideChain, entry.IsApiErrorMessage)
}
