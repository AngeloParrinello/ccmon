package main

//
//import (
//	"testing"
//)
//
//func TestParseSingleJSONLine_ParseJsonLine(t *testing.T) {
//	jsonData := `{
//		  "parentUuid": "8f7fd400-905b-4d18-a9ef-b050b5a92ddc",
//		  "userType": "external",
//		  "cwd": "/Users/test/Downloads/tests",
//		  "sessionId": "b3cebb0f-e3fe-46cb-8487-3387a9193ac4",
//		  "version": "2.1.70",
//		  "gitBranch": "HEAD",
//		  "message": {
//			"model": "claude-sonnet-4-6",
//			"id": "msg_019Pd6q27GGEcmHyuiCMCTYw",
//			"type": "message",
//			"role": "assistant",
//			"content": [
//			  {
//				"type": "tool_use",
//				"id": "toolu_01KaqBL2iKdcMx4rvLdWyzwT",
//				"name": "ToolSearch",
//				"input": {
//				  "query": "select:Glob,Read,Bash",
//				  "max_results": 3
//				},
//				"caller": {
//				  "type": "direct"
//				}
//			  }
//			],
//			"stop_reason": null,
//			"stop_sequence": null,
//			"usage": {
//			  "input_tokens": 3,
//			  "cache_creation_input_tokens": 6665,
//			  "cache_read_input_tokens": 0,
//			  "cache_creation": {
//				"ephemeral_5m_input_tokens": 0,
//				"ephemeral_1h_input_tokens": 6665
//			  },
//			  "output_tokens": 7,
//			  "service_tier": "standard",
//			  "inference_geo": "not_available"
//			}
//		  },
//		  "requestId": "req_011CYmbTfUx59AZegh25r6Br",
//		  "type": "assistant",
//		  "uuid": "2819070c-ec1d-46b6-b12b-9104387d624c",
//		  "timestamp": "2026-03-06T09:32:17.225Z"
//		}`
//
//	result, err := ParseSingleJSONLine(jsonData)
//
//	if err != nil {
//		t.Errorf("Error parsing empty JSON line: %v", err)
//	}
//
//	if result == nil {
//		t.Fatalf("Result is nil")
//	}
//
//	if result.SessionID != "b3cebb0f-e3fe-46cb-8487-3387a9193ac4" {
//		t.Errorf("SessionID is wrong: %v", result.SessionID)
//	}
//
//	if result.Timestamp != "2026-03-06T09:32:17.225Z" {
//		t.Errorf("Timestamp is wrong: %v", result.Timestamp)
//	}
//
//	if result.ParentUUID != "8f7fd400-905b-4d18-a9ef-b050b5a92ddc" {
//		t.Errorf("ParentUUID is wrong: %v", result.ParentUUID)
//	}
//
//	if result.UUID != "2819070c-ec1d-46b6-b12b-9104387d624c" {
//		t.Errorf("UUID is wrong: %v", result.UUID)
//	}
//
//	if result.Message == nil {
//		t.Fatalf("Message is nil")
//	}
//
//	if result.Message.ID != "msg_019Pd6q27GGEcmHyuiCMCTYw" {
//		t.Errorf("Message ID is wrong: %v", result.Message.ID)
//	}
//
//	if result.Message.Role != "assistant" {
//		t.Errorf("Message Role is wrong: %v", result.Message.Role)
//	}
//
//	if result.Message.Model != "claude-sonnet-4-6" {
//		t.Errorf("Model is wrong: %v", result.Message.Model)
//	}
//
//	if result.Message.Usage == nil {
//		t.Fatalf("Message usage is nil")
//	}
//
//	if result.Message.Usage.InputTokens != 3 {
//		t.Errorf("InputTokens is wrong: %v", result.Message.Usage.InputTokens)
//	}
//
//	if result.Message.Usage.CacheCreationInputTokens != 6665 {
//		t.Errorf("CacheCreationInputTokens is wrong: %v", result.Message.Usage.CacheCreationInputTokens)
//	}
//
//	if result.Message.Usage.CacheReadInputTokens != 0 {
//		t.Errorf("CacheReadInputTokens is wrong: %v", result.Message.Usage.CacheReadInputTokens)
//	}
//
//	if result.Message.Usage.OutputTokens != 7 {
//		t.Errorf("OutputTokens is wrong: %v", result.Message.Usage.OutputTokens)
//	}
//}
//
//func TestParseSingleJSONLine_NoUsageData(t *testing.T) {
//	jsonData := `{
//		"uuid":"test-uuid",
//		"parentUuid":"parent-uuid",
//		"sessionId":"session-id",
//		"timestamp":"2026-03-06T09:32:17.225Z",
//		"message":{
//			"id":"msg_test",
//			"role":"assistant",
//			"model":"claude-opus"
//		}
//	}`
//
//	result, err := ParseSingleJSONLine(jsonData)
//
//	if err != nil {
//		t.Errorf("Should not error when usage is null: %v", err)
//	}
//
//	if result == nil {
//		t.Fatalf("Result is nil")
//	}
//
//	if result.Message == nil {
//		t.Fatalf("Message is nil")
//	}
//
//	if result.Message.Usage != nil {
//		t.Errorf("Usage should be nil when not present in JSON")
//	}
//}
//
//func TestParseSingleJSONLine_EmptyUsageData(t *testing.T) {
//	jsonData := `{
//		"uuid":"test-uuid",
//		"parentUuid":"parent-uuid",
//		"sessionId":"session-id",
//		"timestamp":"2026-03-06T09:32:17.225Z",
//		"message":{
//			"id":"msg_test",
//			"role":"assistant",
//			"model":"claude-opus",
//			"usage":{}
//		}
//	}`
//
//	result, err := ParseSingleJSONLine(jsonData)
//
//	if err != nil {
//		t.Errorf("Should not error when usage fields are missing: %v", err)
//	}
//
//	if result == nil || result.Message == nil || result.Message.Usage == nil {
//		t.Fatalf("Result or nested structures are nil")
//	}
//
//	if result.Message.Usage.InputTokens != 0 {
//		t.Errorf("InputTokens = %d, expected 0", result.Message.Usage.InputTokens)
//	}
//	if result.Message.Usage.OutputTokens != 0 {
//		t.Errorf("OutputTokens = %d, expected 0", result.Message.Usage.OutputTokens)
//	}
//	if result.Message.Usage.CacheCreationInputTokens != 0 {
//		t.Errorf("CacheCreationInputTokens = %d, expected 0", result.Message.Usage.CacheCreationInputTokens)
//	}
//	if result.Message.Usage.CacheReadInputTokens != 0 {
//		t.Errorf("CacheReadInputTokens = %d, expected 0", result.Message.Usage.CacheReadInputTokens)
//	}
//}
//
//func TestParseSingleJSONLine_SkipsUserMessages(t *testing.T) {
//	jsonData := `{
//		"uuid":"test-uuid",
//		"parentUuid":"parent-uuid",
//		"sessionId":"session-id",
//		"timestamp":"2026-03-06T09:32:17.225Z",
//		"message":{
//			"id":"msg_test",
//			"role":"user",
//			"model":"claude-opus",
//			"usage":{
//				"input_tokens":10,
//				"output_tokens":5,
//				"cache_creation_input_tokens":0,
//				"cache_read_input_tokens":0
//			}
//		}
//	}`
//
//	result, err := ParseSingleJSONLine(jsonData)
//
//	if err == nil {
//		t.Errorf("Expected error for user message, got nil")
//	}
//
//	if result != nil {
//		t.Errorf("Expected nil result for user message, got %v", result)
//	}
//}
//
//func TestParseSingleJSONLine_SkipsNullMessage(t *testing.T) {
//	jsonData := `{
//		"uuid":"test-uuid",
//		"parentUuid":"parent-uuid",
//		"sessionId":"session-id",
//		"timestamp":"2026-03-06T09:32:17.225Z",
//		"message":null
//	}`
//
//	result, err := ParseSingleJSONLine(jsonData)
//
//	if err == nil {
//		t.Errorf("Expected error for null message, got nil")
//	}
//
//	if result != nil {
//		t.Errorf("Expected nil result for null message, got %v", result)
//	}
//}
