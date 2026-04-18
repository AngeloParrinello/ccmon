package quota

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os/exec"
)

const apiURL = "https://api.anthropic.com/api/oauth/usage"

// UsageResponse is the API response from Anthropic's usage endpoint.
type UsageResponse struct {
	FiveHour Window `json:"five_hour"`
	SevenDay Window `json:"seven_day"`
}

// Window represents a rolling time window's utilization.
type Window struct {
	Utilization float64 `json:"utilization"`
	ResetsAt    string  `json:"resets_at"`
}

type ClaudeCredentials struct {
	ClaudeAiOauth struct {
		AccessToken string `json:"accessToken"`
	} `json:"claudeAiOauth"`
}

// GetToken retrieves the Claude Code OAuth token from the macOS Keychain.
func GetToken() (string, error) {
	out, err := exec.Command(
		"security", "find-generic-password",
		"-s", "Claude Code-credentials",
		"-w",
	).Output()
	if err != nil {
		return "", fmt.Errorf("could not retrieve credentials from Keychain: %w. Make sure you have logged in claude", err)
	}

	var claudeCredentials ClaudeCredentials
	if err := json.Unmarshal(out, &claudeCredentials); err != nil {
		return "", fmt.Errorf("could not parse credentials JSON: %w", err)
	}
	if claudeCredentials.ClaudeAiOauth.AccessToken == "" {
		return "", fmt.Errorf("accessToken is empty; run 'claude login'")
	}
	return claudeCredentials.ClaudeAiOauth.AccessToken, nil
}

// Fetch calls the Anthropic usage API and returns the response.
func Fetch(token string) (*UsageResponse, error) {
	req, err := http.NewRequest(http.MethodGet, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("anthropic-beta", "oauth-2025-04-20")
	req.Header.Set("User-Agent", "claude-code/2.0.32")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("calling API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	var result UsageResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}
	return &result, nil
}
