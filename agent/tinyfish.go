package agent

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const tinyfishEndpoint = "https://agent.tinyfish.ai/v1/automation/run-sse"

// Event types from TinyFish SSE stream
type Event struct {
	Type        string          `json:"type"`
	RunID       string          `json:"runId"`
	Status      string          `json:"status"`
	Purpose     string          `json:"purpose"`
	StreamURL   string          `json:"streamingUrl"`
	ResultJSON  json.RawMessage `json:"resultJson"`
	Timestamp   string          `json:"timestamp"`
	Error       string          `json:"error"`
}

// RunRequest is the payload sent to TinyFish
type RunRequest struct {
	URL           string         `json:"url"`
	Goal          string         `json:"goal"`
	BrowserProfile string        `json:"browser_profile,omitempty"`
	ProxyConfig   *ProxyConfig   `json:"proxy_config,omitempty"`
}

type ProxyConfig struct {
	Enabled     bool   `json:"enabled"`
	CountryCode string `json:"country_code,omitempty"`
}

// ProgressCallback receives live updates while the agent runs
type ProgressCallback func(event Event)

// Run executes a TinyFish automation and returns the final resultJson.
// progressFn is called for each SSE event — useful for streaming to the frontend.
func Run(req RunRequest, progressFn ProgressCallback) (json.RawMessage, string, error) {
	apiKey := os.Getenv("TINYFISH_API_KEY")
	if apiKey == "" {
		return nil, "", fmt.Errorf("TINYFISH_API_KEY not set")
	}

	// Use mock if requested
	if os.Getenv("USE_MOCK") == "true" {
		return mockRun(req)
	}

	body, _ := json.Marshal(req)
	httpReq, err := http.NewRequest("POST", tinyfishEndpoint, bytes.NewReader(body))
	if err != nil {
		return nil, "", err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("X-API-Key", apiKey)

	client := &http.Client{Timeout: 10 * time.Minute}
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, "", fmt.Errorf("tinyfish request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		b, _ := io.ReadAll(resp.Body)
		return nil, "", fmt.Errorf("tinyfish status %d: %s", resp.StatusCode, string(b))
	}

	var streamURL string
	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		raw := strings.TrimPrefix(line, "data: ")
		var ev Event
		if err := json.Unmarshal([]byte(raw), &ev); err != nil {
			continue
		}
		if progressFn != nil {
			progressFn(ev)
		}
		if ev.StreamURL != "" {
			streamURL = ev.StreamURL
		}
		if ev.Type == "COMPLETE" && ev.Status == "COMPLETED" {
			return ev.ResultJSON, streamURL, nil
		}
		if ev.Type == "COMPLETE" && ev.Status != "COMPLETED" {
			return nil, streamURL, fmt.Errorf("agent ended with status: %s — %s", ev.Status, ev.Error)
		}
	}

	return nil, streamURL, fmt.Errorf("SSE stream ended without COMPLETE event")
}

// mockRun returns fake data for development without spending TinyFish credits
func mockRun(req RunRequest) (json.RawMessage, string, error) {
	time.Sleep(2 * time.Second)

	if strings.Contains(req.Goal, "apply") || strings.Contains(req.Goal, "submit") {
		result := map[string]interface{}{
			"success": true,
			"message": "Mock: Application submitted successfully",
		}
		b, _ := json.Marshal(result)
		return b, "https://mock-stream.tinyfish.ai/abc123", nil
	}

	jobs := []map[string]interface{}{
		{
			"title":       "Senior Backend Engineer",
			"company":     "Acme Corp",
			"location":    "Remote",
			"job_url":     "https://jobs.acme.com/senior-backend-1234",
			"salary":      "$120k - $160k",
			"posted_at":   "2 days ago",
		},
		{
			"title":       "Software Engineer - Go",
			"company":     "StartupXYZ",
			"location":    "Bengaluru / Remote",
			"job_url":     "https://wellfound.com/jobs/startupxyz-swe",
			"salary":      "₹25L - ₹45L",
			"posted_at":   "1 day ago",
		},
		{
			"title":       "Backend Developer",
			"company":     "TechMahindra",
			"location":    "Pune",
			"job_url":     "https://naukri.com/job/tech-mahindra-backend-5678",
			"salary":      "Not disclosed",
			"posted_at":   "3 hours ago",
		},
	}
	b, _ := json.Marshal(jobs)
	return b, "", nil
}
